"""Optional root-controlled checkpoint before Docker update startup.

No backup is skipped or replaced. A deployment coordinator can hold this target
start after the source updater has sealed its ordinary backup and fast-forwarded
the checkout. Only that original updater session may consume the permit.
"""
import argparse
import fcntl
import hashlib
import json
import os
from pathlib import Path
import re
import stat
import subprocess
import time

STATE_ROOT=Path('/var/lib/filterest-update-handoff')


def require(value):
    if not value:raise ValueError('Update checkpoint refused')


def canonical(value):
    return (json.dumps(value,sort_keys=True,separators=(',',':'))+'\n').encode()


def sha(value):return hashlib.sha256(value).hexdigest()


def trusted(path,directory=False):
    info=path.lstat()
    require(path.resolve()==path and info.st_uid==0 and stat.S_IMODE(info.st_mode)==(0o755 if directory else 0o644)
            and (stat.S_ISDIR(info.st_mode) if directory else stat.S_ISREG(info.st_mode)))


def read(path):
    trusted(path);require(path.stat().st_size<=65536)
    def pairs(items):
        value={}
        for key,item in items:require(key not in value);value[key]=item
        return value
    return json.loads(path.read_bytes(),object_pairs_hook=pairs)


def process(pid):
    fields=Path('/proc',str(pid),'stat').read_text().rsplit(')',1)[1].split()
    return {'pid':int(pid),'status':fields[0],'session':int(fields[3]),'start_ticks':int(fields[19])}


def wait(root,for_update,expected_context):
    require(root.is_absolute() and root.resolve()==root)
    directory=STATE_ROOT/sha(str(root).encode())
    if not directory.exists() and not directory.is_symlink():
        require(not expected_context);return
    trusted(STATE_ROOT,True);trusted(directory,True)
    intent=read(directory/'intent.json');ctx=intent['context']
    require(for_update and expected_context==sha(canonical(ctx)) and re.fullmatch(r'[a-f0-9]{64}',expected_context)
            and intent['installation']==str(root) and intent['format']=='filterest-update-handoff-v1')
    git=subprocess.run(['git','-C',str(root),'rev-parse','HEAD'],check=True,capture_output=True,text=True)
    require(git.stdout.strip()==ctx['target']['commit'])
    # Release manifests are published artifacts, not tracked checkout files.
    # Their approved digest is bound in the root-owned intent; compare the exact
    # tracked commit and version requirements here without inventing a path.
    require((root/'app/VERSION_APP').read_text().strip()==ctx['target']['version']
            and (root/'app/VERSION_DB').read_text().strip()==ctx['target']['db_version'])
    session=read(directory/'session.json')
    require(session['intent_sha256']==sha(canonical(intent)))
    leader=session['process'];require(os.getsid(0)==leader['session'])
    lock=root/'data/runtime/filterest-update.lock'
    require(lock.resolve()==lock and lock.is_file())
    with lock.open('rb') as descriptor:
        while True:
            current=process(leader['pid'])
            require(current['start_ticks']==leader['start_ticks'] and current['session']==leader['session']
                    and current['status'] not in ('Z','X'))
            try:fcntl.flock(descriptor,fcntl.LOCK_EX|fcntl.LOCK_NB)
            except BlockingIOError:pass
            else:raise ValueError('Original updater no longer holds its lock')
            require(read(directory/'intent.json')==intent and read(directory/'session.json')==session)
            if (directory/'abort.json').exists():raise ValueError('Checkpoint aborted')
            permit=directory/'permit.json'
            if permit.exists() or permit.is_symlink():
                value=read(permit)
                require(value['context']==ctx and value['intent_sha256']==sha(canonical(intent))
                        and value['session_sha256']==sha(canonical(session))
                        and all(re.fullmatch(r'[a-f0-9]{64}',value[key]) for key in
                                ('checkpoint_sha256','copy_sha256','mint_restore_sha256','reader_closed_sha256','source_frozen_sha256')))
                return
            time.sleep(.25)


def main():
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--root',required=True,type=Path)
    parser.add_argument('--for-update',action='store_true')
    args=parser.parse_args()
    wait(args.root,args.for_update,os.environ.get('FILTEREST_UPDATE_HANDOFF_CONTEXT',''))


if __name__=='__main__':
    try:main()
    except Exception:raise SystemExit('Update checkpoint refused; keep maintenance enabled and inspect the coordinator.') from None
