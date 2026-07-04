import argparse
from .runner import run_suite

def main():
    parser = argparse.ArgumentParser(prog="aegisdrive_testbench")
    sub = parser.add_subparsers(dest="command", required=True)
    run = sub.add_parser("run")
    run.add_argument("--case")
    run.add_argument("--suite", default="full_acceptance")
    run.add_argument("--profile", default="local")
    args = parser.parse_args()
    run_suite(case_id=args.case, suite=args.suite, profile=args.profile)
