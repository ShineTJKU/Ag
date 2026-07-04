import subprocess
import os
import sys

# Set environment variables
env = os.environ.copy()
env['PYTHONPATH'] = r'C:\Users\29170\Desktop\AegisDrive'
env['AEGIS_GATEWAY_URL'] = 'http://127.0.0.1:8200'

sim_dir = r'C:\Users\29170\Desktop\AegisDrive\apps\vehicle-simulator'
python_exe = os.path.join(sim_dir, '.venv', 'Scripts', 'python.exe')

# Start uvicorn
cmd = [python_exe, '-m', 'uvicorn', 'src.main:app', '--host', '0.0.0.0', '--port', '8400', '--log-level', 'warning']

print(f"Starting simulator: {' '.join(cmd)}")
print(f"Working directory: {sim_dir}")

proc = subprocess.Popen(
    cmd,
    cwd=sim_dir,
    env=env,
    stdout=subprocess.PIPE,
    stderr=subprocess.STDOUT,
    bufsize=1,
    universal_newlines=True
)

print(f"Simulator PID: {proc.pid}")

# Read output for 5 seconds
import time
start_time = time.time()
while time.time() - start_time < 5:
    if proc.poll() is not None:
        print(f"Process exited with code {proc.returncode}")
        break
    if proc.stdout:
        line = proc.stdout.readline()
        if line:
            print(line.strip())
    time.sleep(0.1)

if proc.poll() is None:
    print("Simulator is running!")
    sys.exit(0)
else:
    print("Simulator failed to start")
    sys.exit(1)
