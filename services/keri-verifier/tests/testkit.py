from __future__ import annotations
from typing import List, Tuple
from keri.core import signing, coring, eventing


class ControllerActor:
    'Gateway/controller actor: emits signed KERI events for one AID.'

    def __init__(self):
        self._signers: List[signing.Signer] = []
        self._emitted = 0

    def _next_signer(self):
        return signing.Salter(tier=coring.Tiers.low).signer()

    def inception(self, keys=None) -> Tuple[dict, List[dict]]:
        s = self._next_signer()
        if keys is None:
            keys = [s.verfer.qb64]
        icp = eventing.incept(keys=keys, isith=str(keys.__len__()))
        self._signers.append(s)
        self._emitted = 0
        return dict(icp.ked), self._sign(icp, s)

    def rotate(self, pre, prior_dig, keys=None, sn=None) -> Tuple[dict, List[dict]]:
        s = self._next_signer()
        if keys is None:
            keys = [s.verfer.qb64]
        if sn is None:
            self._emitted += 1
            sn = self._emitted
        else:
            self._emitted = max(self._emitted, sn)
        rot = eventing.rotate(pre=pre, keys=keys, dig=prior_dig, sn=sn)
        self._signers.append(s)
        return dict(rot.ked), self._sign(rot, s)

    def _sign(self, serder, signer):
        sig = signer.sign(serder.raw, index=0)
        return [{'raw': sig.raw.hex(), 'index': 0}]

    def sign_raw(self, raw: bytes, key_index: int = 0):
        sig = self._signers[key_index].sign(raw, index=0)
        return [{'raw': sig.raw.hex(), 'index': 0}]


def new_controller():
    'Return a fresh Gateway/controller actor for generating signed events.'
    return ControllerActor()
