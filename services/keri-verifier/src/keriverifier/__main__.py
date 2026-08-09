"""keri-verifier entry point — hosts the falcon app under waitress."""
import argparse
import sys

from waitress import serve

from keriverifier import create_app, KELEngine


def main(argv=None):
    parser = argparse.ArgumentParser(prog="keri-verifier", description="RM2-01 KERI verifier service")
    parser.add_argument("--listen", default="0.0.0.0")
    parser.add_argument("--port", type=int, default=8600)
    args = parser.parse_args(argv)

    engine = KELEngine()
    app = create_app(engine)
    print(f"keri-verifier listening on {args.listen}:{args.port}", flush=True)
    serve(app, host=args.listen, port=args.port, threads=4)
    return 0


if __name__ == "__main__":
    sys.exit(main())
