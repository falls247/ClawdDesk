"""release/ClawdDesk.exe と同梱ファイルから配布ZIPを release/ に作成する。先に scripts/test.sh を実行すること。

README.md が相対パスで参照するファイル（画像など）も自動で同梱する。参照先が無ければ中断する。
"""
import re
import sys
import zipfile
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
REL = ROOT / 'release'
VERSION = '1.2.2'
FILES = {
    'ClawdDesk.exe': REL / 'ClawdDesk.exe',
    'Go-LICENSE.txt': ROOT / 'Go-LICENSE.txt',
    'hooks.py': ROOT / 'hooks.py',
    'README.md': ROOT / 'README.md',
}
# Markdown のリンク・画像 [..](path) と HTML の src/href="path"
LINK = re.compile(r'\]\(\s*<?([^)\s>]+)>?(?:\s+"[^"]*")?\s*\)|(?:src|href)\s*=\s*"([^"]+)"')


def local_links(md: Path):
    """md 内の相対リンク先（外部URL・アンカーを除く）を ROOT からの相対パスで返す。"""
    text = re.sub(r'```.*?```|`[^`\n]*`', '', md.read_text(encoding='utf-8'), flags=re.S)
    for m in LINK.finditer(text):
        target = (m.group(1) or m.group(2)).split('#')[0].split('?')[0]
        if not target or re.match(r'^[a-z][a-z0-9+.-]*:', target, re.I) or target.startswith('/'):
            continue
        yield (md.parent / target).resolve().relative_to(ROOT).as_posix()


def main():
    files = dict(FILES)
    missing = []
    for rel in local_links(ROOT / 'README.md'):
        src = ROOT / rel
        if src.is_file():
            files.setdefault(rel, src)
        else:
            missing.append(rel)
    if missing:
        sys.exit(f'README.md のリンク先が見つからない: {", ".join(missing)}')

    zip_path = REL / f'ClawdDesk-v{VERSION}-Windows-x64.zip'
    with zipfile.ZipFile(zip_path, 'w', zipfile.ZIP_DEFLATED) as z:
        for name, src in files.items():
            z.write(src, f'ClawdDesk/{name}')
    print(zip_path, zip_path.stat().st_size, 'bytes')
    for name in files:
        print(' ', name)


if __name__ == '__main__':
    main()
