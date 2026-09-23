import os, sys

MODEL = sys.argv[1]
LOG = sys.argv[2]

if os.fork() > 0:
    sys.exit(0)

os.setsid()

if os.fork() > 0:
    sys.exit(0)

os.chdir(os.path.dirname(os.path.abspath(__file__)))
os.umask(0)

devnull = os.open(os.devnull, os.O_RDWR)
os.dup2(devnull, 0)

logfd = os.open(LOG, os.O_WRONLY | os.O_CREAT | os.O_APPEND, 0o644)
os.dup2(logfd, 1)
os.dup2(logfd, 2)
os.close(devnull)
os.close(logfd)

os.execvp('python3', ['python3', 'run_spotcheck_thinkfix.py', MODEL])
