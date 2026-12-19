"""Wait, then run a command: the pilot's stand-in for a scan that takes too long."""
import subprocess
import sys
import time

time.sleep(float(sys.argv[1]))
sys.exit(subprocess.run(sys.argv[2:]).returncode)
