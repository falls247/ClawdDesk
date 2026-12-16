"""release/ClawdDesk.exe と同梱ファイルから配布ZIPを release/ に作成する。先に scripts/test.sh を実行すること。"""
import zipfile
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
REL = ROOT / 'release'
VERSION = '1.0.0'
FILES = {
    'ClawdDesk.exe': REL / 'ClawdDesk.exe',
    'Go-LICENSE.txt': ROOT / 'Go-LICENSE.txt',
    'hooks.py': ROOT / 'hooks.py',
    'README.md': ROOT / 'README.md',
}

zip_path = REL / f'ClawdDesk-v{VERSION}-Windows-x64.zip'
with zipfile.ZipFile(zip_path, 'w', zipfile.ZIP_DEFLATED) as z:
    for name, src in FILES.items():
        z.write(src, f'ClawdDesk/{name}')
print(zip_path, zip_path.stat().st_size, 'bytes')
