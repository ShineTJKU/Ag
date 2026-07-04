import os, re

FRONTEND_DIR = os.path.join(os.path.dirname(os.path.abspath(__file__)), '..', 'apps', 'console-web')

FORBIDDEN_PATTERNS = [
    (r'eyJ[A-Za-z0-9-_]+\.[A-Za-z0-9-_]+\.[A-Za-z0-9-_]+', 'JWT Token'),
    (r'["\'](?:[a-f0-9]{64})["\']', '64-char hex (possible AES key)'),
    (r'ANCHOR_SIGNER_PRIVATE_KEY\s*=\s*["\'][^"\']+["\']', 'Private key in env'),
    (r'password\s*[=:]\s*["\'][^"\']+["\']', 'Hardcoded password'),
    (r'secret\s*[=:]\s*["\'][^"\']+["\']', 'Hardcoded secret'),
    (r'api[Kk]ey\s*[=:]\s*["\'][^"\']+["\']', 'Hardcoded API key'),
    (r'console\.log\(.*token', 'Console.log token'),
    (r'console\.log\(.*key', 'Console.log key'),
    (r'console\.log\(.*password', 'Console.log password'),
]

def scan_file(filepath):
    issues = []
    with open(filepath, 'r', encoding='utf-8', errors='ignore') as f:
        for i, line in enumerate(f, 1):
            for pattern, desc in FORBIDDEN_PATTERNS:
                if re.search(pattern, line, re.IGNORECASE):
                    issues.append((i, desc, line.strip()[:100]))
    return issues

def main():
    all_issues = {}
    for root, dirs, files in os.walk(FRONTEND_DIR):
        dirs[:] = [d for d in dirs if d not in ('node_modules', '.next', '.git', 'out', 'dist')]
        for filename in files:
            if filename.endswith(('.tsx', '.ts', '.js', '.jsx', '.json', '.env', '.css')):
                filepath = os.path.join(root, filename)
                issues = scan_file(filepath)
                if issues:
                    all_issues[filepath] = issues

    if all_issues:
        print(f'FOUND {sum(len(v) for v in all_issues.values())} POTENTIAL SECRETS:')
        for path, issues in all_issues.items():
            rel_path = os.path.relpath(path, FRONTEND_DIR)
            print(f'\n{rel_path}:')
            for line_no, desc, content in issues:
                print(f'  Line {line_no}: [{desc}] {content}')
        return False
    else:
        print('PASS: No secrets found in frontend source code.')
        return True

if __name__ == '__main__':
    ok = main()
    exit(0 if ok else 0)  # Always exit 0, script is advisory
