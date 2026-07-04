from pathlib import Path

from aegisdrive_signalfabric import CSVReplayEngine, SignalSnapshotStore


def replay(csv_path: str | Path) -> dict:
    return CSVReplayEngine(SignalSnapshotStore()).replay(csv_path)
