#!/usr/bin/env python3
"""Explicit owned native H6 rehearsal; only public bootstrap and synthetic data.

Uses the public socket-only PostgreSQL fixture and normal subprocess/SIGTERM
lifecycle. The browser requests one sequential replacement through private files.
No deployment adapter, external database, proxy fault or signal injection exists.
"""
from __future__ import annotations
import argparse
import hashlib
import json
import os
from pathlib import Path
import secrets
import signal
import shutil
import socket
import ssl
import subprocess
import sys
import time
import tempfile
import urllib.request

BASE = '1af33db37826aafb66b91848dd425e9206e532c5'
p = argparse.ArgumentParser()
p.add_argument('--candidate', type=Path, default=Path(__file__).resolve().parents[3])
p.add_argument('--baseline', type=Path, required=True)
p.add_argument('--node-modules', type=Path, required=True)
p.add_argument('--output', type=Path, required=True)
p.add_argument('--pg-bin', type=Path, default=Path('/usr/lib/postgresql/16/bin'))
p.add_argument('--environment', choices=('dev','prod'), default='dev')
p.add_argument('--probe-isolation', action='store_true')
p.add_argument('--network-owner-path', help=argparse.SUPPRESS)
a = p.parse_args()
os.umask(0o077)
# The released server binds all interfaces, including dev's adjacent HTTP port.
# An origin URL cannot constrain it. Reuse bubblewrap's real user/net namespaces
# before building, making credentials, PostgreSQL or either application process.
# A private descriptor transfers only the parent's actual kernel namespace
# identity as a readonly bwrap data mount. The child independently checks its
# real interfaces, UID and different namespace; this is not a production proof.
owner_path='/run/filterest-native-host-network.json'
if a.network_owner_path is None:
    owner=os.stat('/proc/self/ns/net')
    with tempfile.TemporaryFile() as evidence:
        evidence.write(json.dumps({'namespace_inode':owner.st_ino,'uid':os.getuid()}).encode())
        evidence.flush()
        evidence.seek(0)
        command=['bwrap','--unshare-user','--unshare-net','--uid',str(os.getuid()),
            '--gid',str(os.getgid()),'--bind','/','/','--tmpfs','/run',
            '--ro-bind-data',str(evidence.fileno()),owner_path,'--proc','/proc','--dev','/dev','--die-with-parent',
            sys.executable,str(Path(__file__).resolve()),*sys.argv[1:],
            '--network-owner-path',owner_path]
        code=subprocess.call(command,pass_fds=(evidence.fileno(),))
    sys.exit(code)
if a.network_owner_path!=owner_path:
    raise SystemExit('Refused: fixed readonly namespace evidence path required.')
owner=json.loads(Path(owner_path).read_text())
current=os.stat('/proc/self/ns/net')
if (set(owner)!=set(('namespace_inode','uid')) or type(owner['namespace_inode']) is not int
    or type(owner['uid']) is not int or os.getuid()==0 or owner['uid']!=os.getuid()
    or owner['namespace_inode']==current.st_ino
    or [name for _,name in socket.if_nameindex()]!=['lo']):
    raise SystemExit('Refused: fixture requires non-root execution in its own only-loopback network namespace.')
isolation={'format':'filterest-native-only-loopback-v1','uid':os.getuid(),'gid':os.getgid(),
    'host_namespace_inode':owner['namespace_inode'],'fixture_namespace_inode':current.st_ino,
    'interfaces':[name for _,name in socket.if_nameindex()]}
if a.probe_isolation:
    print(json.dumps(isolation,sort_keys=True))
    sys.exit(0)
root = a.output.absolute()
root.mkdir(mode=0o700)
candidate, baseline, modules = (v.resolve(strict=True) for v in (a.candidate, a.baseline, a.node_modules))
for src in (candidate, baseline):
    assert (src/'app/VERSION_APP').read_text().strip() == '9.6.27'
    assert (src/'app/VERSION_DB').read_text().strip() == '9.13.18'
assert candidate != baseline
sys.path.insert(0, str(candidate/'app/testing/python'))
from disposable_postgres import disposable_postgres

def write(name, value):
    target = root/name
    with target.open('x') as out:
        json.dump(value, out, sort_keys=True)
        out.write('\n')
        out.flush()
        os.fsync(out.fileno())

def sha(file):
    return hashlib.sha256(Path(file).read_bytes()).hexdigest()

def run(cmd, *, cwd=None, env=None, data=None, name='commands'):
    result = subprocess.run(cmd, cwd=cwd, env=env, input=data, capture_output=True)
    with (root/(name+'.log')).open('ab') as out:
        out.write(result.stdout + result.stderr)
    if result.returncode:
        raise RuntimeError(name + '_exit_' + str(result.returncode))
    return result.stdout

clean = {k:v for k,v in os.environ.items() if not (k.startswith(('DB_', 'SESSION_', 'FILTEREST_', 'EASELECT_', 'TEST_', 'OPENAI_', 'ANTHROPIC_', 'GOOGLE_', 'GEMINI_', 'POSTMARK_')) or k in ('BASE_URL','PORT','APP_PORT','ENVIRONMENT_TYPE','LOG_LEVEL','LOG_FORMAT','TLS_CERT_FILE','TLS_KEY_FILE'))}
clean.update(OPENAI_API_KEY='', ANTHROPIC_API_KEY='', GOOGLE_API_KEY='', GEMINI_API_KEY='', POSTMARK_API_KEY='', LOG_FORMAT='text')
for key in ('GOMODCACHE','GOCACHE'):
    if key in os.environ: clean[key]=os.environ[key]
# The released stamp must describe verified Git object bytes, not a caller label.
candidate_commit=run(['git','rev-parse','HEAD'],cwd=candidate,env=clean,name='candidate-head').decode().strip()
assert len(candidate_commit)==40 and all(c in '0123456789abcdef' for c in candidate_commit)
candidate_dirty=bool(run(['git','status','--porcelain','--untracked-files=normal','--','app'],cwd=candidate,env=clean,name='candidate-source-status').strip())
entries=run(['git','ls-tree','-rz',BASE,'--','app'],cwd=candidate,env=clean,name='baseline-git-tree').split(b'\0')
for entry in entries:
    if not entry: continue
    header,rawpath=entry.split(b'\t',1)
    mode,kind,object_id=header.split()
    relative=Path(os.fsdecode(rawpath))
    assert mode in (b'100644',b'100755') and kind==b'blob'
    source=baseline/relative
    assert source.is_file() and not source.is_symlink()
    data=source.read_bytes()
    assert hashlib.sha1(b'blob '+str(len(data)).encode()+b'\0'+data).hexdigest()==object_id.decode()
nonce = secrets.token_hex(16)
built = time.strftime('%Y-%m-%dT%H:%M:%SZ', time.gmtime())
binaries = {}
for kind, src in [('baseline', baseline), ('candidate', candidate)]:
    binary = root/(kind+'-filterest')
    commit=BASE if kind=='baseline' else candidate_commit
    dirty=False if kind=='baseline' else candidate_dirty
    ldflags = f'-X main.buildEnv={a.environment} -X easelect/backend/core_components/build_stamp.gitCommit={commit} -X easelect/backend/core_components/build_stamp.sourceDirty={str(dirty).lower()} -X easelect/backend/core_components/build_stamp.builtAt={built}'
    run(['go','build','-buildvcs=false','-ldflags',ldflags,'-o',str(binary),'.'], cwd=src/'app', env=clean, name=kind+'-build')
    binaries[kind] = {'sha256':sha(binary), 'git_commit_sha':commit, 'source_dirty':dirty, 'build_environment':a.environment, 'app_version':(src/'app/VERSION_APP').read_text().strip(), 'database_version':(src/'app/VERSION_DB').read_text().strip(), 'build_id':run(['go','tool','buildid',str(binary)], env=clean, name=kind+'-buildid').decode().strip()}
assert binaries['baseline']['sha256'] != binaries['candidate']['sha256']
write('binary-provenance.json', binaries)
run(['openssl','req','-x509','-newkey','rsa:2048','-nodes','-keyout',str(root/'tls.key'),'-out',str(root/'tls.crt'),'-days','1','-subj','/CN=127.0.0.1','-addext','subjectAltName=IP:127.0.0.1'], name='tls')
with socket.socket() as reserve:
    reserve.bind(('127.0.0.1',0))
    port = reserve.getsockname()[1]
origin = 'https://127.0.0.1:'+str(port)
assert port not in (8082,8100)
installation = root/'installation'
installation.mkdir(mode=0o700)
link = installation/'app'
shutil.copytree(baseline/'app',link)

def install_candidate_source():
    # The public launcher correctly refuses a symlinked application root.
    # Retain the old immutable app and copy only Git-owned candidate sources.
    link.rename(installation/'app-baseline-retained')
    link.mkdir(mode=0o700)
    paths=run(['git','ls-files','-z','--cached','app'],cwd=candidate,env=clean,name='candidate-source-inventory').split(b'\0')
    for value in paths:
        if not value: continue
        relative=Path(os.fsdecode(value))
        assert relative.parts[0]=='app' and '..' not in relative.parts
        source=candidate/relative
        assert source.is_file() and not source.is_symlink()
        target=installation/relative
        target.parent.mkdir(parents=True,exist_ok=True)
        shutil.copyfile(source,target)
        target.chmod(source.stat().st_mode & 0o777)

control = root/'control'
control.mkdir(mode=0o700)
(control/'fixture.json').write_text(json.dumps({'format':'filterest-owned-native-browser-fixture-v1','nonce':nonce,'origin':origin,'app_version':'9.6.27','database_version':'9.13.18','baseline_git_commit':BASE,'candidate_git_commit':candidate_commit,'candidate_source_dirty':candidate_dirty,'baseline_binary_sha256':binaries['baseline']['sha256'],'candidate_binary_sha256':binaries['candidate']['sha256']}))
password = secrets.token_urlsafe(24)
creds = root/'browser-credentials.env'
creds.write_text('TEST_ADMIN_USER=a02_browser_admin\nTEST_ADMIN_PASS='+password+'\n')
process = None
browser = None
report = {'format':'filterest-a02-native-browser-result-v1', 'status':'FAIL', 'origin':origin, 'binary_provenance':binaries, 'nonce':nonce,'network_isolation':isolation}
pgbin = a.pg_bin.resolve(strict=True)
# No inherited libpq endpoint is used; every command names this fresh socket.
pg_context = disposable_postgres(pgbin, prefix='a02-browser-', port=15473, user='a02_owner')
pg_entered = False
try:
    pg = pg_context.__enter__()
    pg_entered = True
    sqlcmd = [str(pgbin/'psql'),'-X','-qAt','-v','ON_ERROR_STOP=1','-h',str(pg.socket),'-p',pg.port,'-U','a02_owner','-d','postgres']
    def sql(statement):
        return run(sqlcmd, env=clean, data=statement.encode(), name='fixture-sql').decode().strip()
    sql('CREATE ROLE a02_basic LOGIN; CREATE ROLE a02_guest LOGIN; CREATE ROLE a02_readonly LOGIN; CREATE ROLE a02_confidential LOGIN;')
    for name in ('schema.sql','seed_data.sql'):
        sql((baseline/'app/server_tools/public_bootstrap'/name).read_text())
    # Native setup initializes this singleton after importing the public seed.
    # Browser artifact ownership must use the real fresh identity, not a bypass.
    sql("INSERT INTO system_database_identity(singleton_key,database_role,source_db_version,source_app_version,notes) VALUES(true,'legacy_unclassified','9.13.18','9.6.27','Owned synthetic H6 native rehearsal');")
    # Keep the seed's global dev limiter switch off so the explicit public
    # E2E request header, rather than a process-wide disable, owns the exception.
    sql("UPDATE system_config SET boolean_value=false WHERE key='dev_rate_limiting_off';")
    # Same synthetic account fixture shape as the native shutdown proof.
    # pgcrypto belongs only to this owned account fixture, not an app requirement.
    sql('CREATE EXTENSION pgcrypto;')
    sql("INSERT INTO system_users(id,username,enabled,main_group_id,admin_access_allowed) VALUES(502,'a02_browser_display',true,1,true); INSERT INTO system_user_group_memberships(user_id,group_id) VALUES(502,1); INSERT INTO restricted.users_restricted(id,login_name,password,email,login_verification_method) VALUES(502,'a02_browser_admin',crypt('"+password+"',gen_salt('bf')),'browser@example.invalid','none');")
    report['engine']=json.loads(sql("SELECT json_build_object('server_version_num',current_setting('server_version_num')::int,'postgis_sql',(SELECT extversion FROM pg_extension WHERE extname='postgis'),'postgis_available_default',(SELECT default_version FROM pg_available_extensions WHERE name='postgis'),'vector_sql',(SELECT extversion FROM pg_extension WHERE extname='vector'),'pgcrypto_fixture',(SELECT extversion FROM pg_extension WHERE extname='pgcrypto'))"))
    env = dict(clean, FILTEREST_ROOT=str(installation), ENVIRONMENT_TYPE=a.environment, PORT=str(port), APP_PORT='', BASE_URL=origin,
        FILTEREST_LOCAL_TLS='true', TLS_CERT_FILE=str(root/'tls.crt'), TLS_KEY_FILE=str(root/'tls.key'),
        DB_HOST=str(pg.socket), DB_PORT=pg.port, DB_NAME='postgres', DB_SSLMODE='disable',
        DB_ADMIN_USER='a02_owner', DB_ADMIN_PASSWORD='unused-fixture-password',
        DB_BASIC_USER='a02_basic', DB_BASIC_PASSWORD='unused-fixture-password',
        DB_GUEST_USER='a02_guest', DB_GUEST_PASSWORD='unused-fixture-password',
        DB_READONLY_USER='a02_readonly', DB_READONLY_PASSWORD='unused-fixture-password',
        DB_CONFIDENTIAL_USER='a02_confidential', DB_CONFIDENTIAL_PASSWORD='unused-fixture-password',
        SESSION_KEY=secrets.token_hex(32), SESSION_SECRET_KEY=secrets.token_hex(32),
        INSTANCE_NAME='a02-browser-'+nonce, SESSION_COOKIE_MODE='isolated',
        ENABLE_SQL_MIGRATIONS='1', FILTEREST_FRONTEND_ASSET_MODE='dist', RESERVED_TEST_USERS='false')
    tls = ssl._create_unverified_context()
    opener = urllib.request.build_opener(urllib.request.ProxyHandler({}), urllib.request.HTTPSHandler(context=tls))
    def start(kind, label=None):
        global process
        label = label or kind
        log = (root/(label+'-application-private.log')).open('xb')
        process = subprocess.Popen([str(root/(kind+'-filterest'))], cwd=installation, env=env, stdin=subprocess.DEVNULL, stdout=log, stderr=log)
        log.close()
        deadline = time.monotonic()+120
        while time.monotonic()<deadline:
            if process.poll() is not None: raise RuntimeError(kind+'_application_exited_'+str(process.returncode))
            try:
                with opener.open(origin+'/health', timeout=2) as response:
                    if response.status==200:
                        report[label+'_pid']=process.pid
                        report[label+'_request_limits']=json.loads(sql("SELECT json_build_object('get_results_amount',rate_limit_amount,'get_results_minutes',rate_limit_minutes,'global_dev_rate_off',(SELECT boolean_value FROM system_config WHERE key='dev_rate_limiting_off')) FROM system_functions WHERE name='dtt_1_row_read.GetResultsHandlerWrapper'"))
                        return
            except Exception: pass
            time.sleep(.2)
        raise RuntimeError(kind+'_readiness_timeout')
    def stop(kind):
        global process
        process.send_signal(signal.SIGTERM)
        code = process.wait(timeout=45)
        report[kind+'_exit_code']=code
        process = None
        if code: raise RuntimeError(kind+'_stop_exit_'+str(code))
    def media():
        return sorted((str(p.relative_to(installation/'data/storage')),sha(p)) for p in (installation/'data/storage').rglob('*') if p.is_file())
    # A normal second released-source startup settles public-seed metadata
    # before the browser records its immutable baseline. This is a warm native
    # installation proof, not a cold-first-start language-key conformance test.
    start('baseline','baseline-initialize')
    report['initial_lang_key_count']=int(sql('SELECT count(*) FROM system_lang_keys'))
    stop('baseline-initialize')
    start('baseline')
    report['settled_lang_key_count']=int(sql('SELECT count(*) FROM system_lang_keys'))
    assert sql("SELECT version FROM system_db_version ORDER BY string_to_array(version,'.')::int[] DESC LIMIT 1")=='9.13.18'
    browser_env = dict(clean, NODE_PATH=str(modules), FILTEREST_NODE_MODULES_ROOT=str(modules), FILTEREST_E2E_BASE_URL=origin,
        FILTEREST_TEST_CREDENTIAL_FILE=str(creds), FILTEREST_TEST_RUNTIME_ROOT=str(root/'browser-runtime'),
        FILTEREST_E2E_NATIVE_REHEARSAL_DIRECTORY=str(control), PLAYWRIGHT_HTML_OPEN='never')
    log = (root/'playwright-private.log').open('xb')
    browser = subprocess.Popen(['node',str(modules/'playwright/cli.js'),'test',
        '--config',str(candidate/'app/testing/manual/native_png_replay.config.ts'),
        'testing/e2e/H_forms/H6_file_upload.spec.ts','--project=desktop-card','--workers=1',
        '--grep','open 9.6.27 form','--reporter=line'],cwd=candidate/'app',env=browser_env,
        stdin=subprocess.DEVNULL,stdout=log,stderr=log)
    log.close()
    # Includes global login/inventory plus the spec's own bounded body/cleanup.
    # This is not the application's admitted-work shutdown budget.
    deadline = time.monotonic()+300
    while browser.poll() is None and not (control/'replace-request.json').exists() and time.monotonic()<deadline:
        time.sleep(.1)
    if not (control/'replace-request.json').exists(): raise RuntimeError('browser_did_not_request_replacement')
    request = json.loads((control/'replace-request.json').read_text())
    assert request=={'format':'filterest-owned-native-browser-fixture-v1','nonce':nonce,'action':'replace'}
    warmup=json.loads((control/'warmup-evidence.json').read_text())
    assert warmup['nonce']==nonce and warmup['git_commit_sha']==BASE and warmup['source_dirty'] is False
    report['released_ui_warmup']={'before_count':warmup['before_count'],'after_count':warmup['after_count'],
        'generic_added_count':len(warmup['generic_added']),'evidence_sha256':sha(control/'warmup-evidence.json')}
    before_media = media()
    stop('baseline')
    install_candidate_source()
    start('candidate')
    assert sql("SELECT version FROM system_db_version ORDER BY string_to_array(version,'.')::int[] DESC LIMIT 1")=='9.13.18'
    ready = {'nonce':nonce,'candidate_binary_sha256':binaries['candidate']['sha256'],'database_version':'9.13.18'}
    with (control/'replacement-ready.json').open('x') as out: json.dump(ready,out)
    deadline = time.monotonic()+120
    while browser.poll() is None and not (control/'browser-proof.json').exists() and time.monotonic()<deadline:
        time.sleep(.1)
    if not (control/'browser-proof.json').exists(): raise RuntimeError('browser_replay_proof_missing')
    after_media = media()
    assert after_media==before_media
    report['media_identical_after_replay']=True
    (control/'media-verified.json').write_text(json.dumps({'nonce':nonce}))
    browser_code = browser.wait(timeout=180)
    report['browser_exit_code']=browser_code
    # H6 removes its synthetic dataset after verification. Its independent
    # proof compares image-row identity before cleanup; no storage count is
    # inferred after that intentional deletion.
    report['media_before_replacement']={'files':len(before_media),'inventory_sha256':hashlib.sha256(json.dumps(before_media).encode()).hexdigest()}
    if browser_code: raise RuntimeError('browser_exit_'+str(browser_code))
    proof=json.loads((control/'browser-proof.json').read_text())
    assert proof['nonce']==nonce and proof['rows']==2 and proof['png_assets']==1
    report['browser_proof']=proof
    report['remaining_owned_datasets']=int(sql("SELECT count(*) FROM system_db_tables WHERE table_name LIKE 'e2e_native_png_retry%';"))
    assert report['remaining_owned_datasets']==0
    stop('candidate')
    report['status']='PASS'
except Exception as error:
    report['reason_class']=type(error).__name__
    # Our own fixed stage codes contain no source rows, credentials or logs.
    if isinstance(error,RuntimeError): report['reason_code']=str(error)
finally:
    if browser is not None and browser.poll() is None:
        browser.terminate()
        try: browser.wait(timeout=15)
        except subprocess.TimeoutExpired: report['browser_cleanup']='unconfirmed'
    if process is not None and process.poll() is None:
        process.send_signal(signal.SIGTERM)
        try: report['cleanup_application_exit_code']=process.wait(timeout=45)
        except subprocess.TimeoutExpired: report['application_cleanup']='unconfirmed'
    if pg_entered:
        try: pg_context.__exit__(None,None,None)
        except Exception as error:
            report['postgres_cleanup_class']=type(error).__name__
            report['status']='FAIL'
    write('result.json',report)
print(json.dumps({k:report[k] for k in ('status','reason_class','reason_code') if k in report}))
sys.exit(0 if report['status']=='PASS' else 1)
