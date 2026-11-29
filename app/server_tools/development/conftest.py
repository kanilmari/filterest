"""Let the development tools' own tests import Filterest modules.

Connects `pytest app/server_tools/development/<tool>/tests` with the same `app/`
import root that the default suite uses. Exists because these tests run outside
`app/testing/python/`, whose conftest is not loaded for them.
"""

from __future__ import annotations

from pathlib import Path
import sys


_APP_ROOT = Path(__file__).resolve().parents[2]
# Import this checkout only, as the default suite does; adding its parent could
# expose a sibling checkout named filterest and redirect later imports.
if str(_APP_ROOT) not in sys.path:
    sys.path.insert(0, str(_APP_ROOT))
