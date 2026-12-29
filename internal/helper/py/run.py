import runpy
import sys
from pathlib import Path

sys.path[:0] = [str(Path(__file__).resolve().parent), sys.argv[1]]
module = sys.argv[2]
sys.argv[1:3] = []
runpy.run_module(module, run_name="__main__", alter_sys=True)
