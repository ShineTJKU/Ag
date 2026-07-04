"""
Original OTA hash verification logic extracted from CagriCatik Automotive-OTA.

Source: simulator/gateway/downloader.py (lines 28-39)
       simulator/gateway/ota_agent.py  (lines 282-288, hash-after-patch)
Commit: b543e34504f99508e8f6301015bb121883d58afa
License: MIT

This module contains the SHA256 hash verification extracted from
ArtifactDownloader.verify_hash() and the hash-after-patching check in
OTAAgent.handle_downloading().
"""

import hashlib


class OtaHashVerifier:
    """SHA256 hash verifier extracted from downloader.py (lines 28-39).

    Verifies that a local file or byte buffer matches an expected SHA256
    hex digest.
    """

    @staticmethod
    def sha256_of_file(filepath):
        """Compute SHA256 hex digest of a file by reading in chunks.

        Original logic: downloader.py lines 31-35
            sha256 = hashlib.sha256()
            with open(path, "rb") as f:
                for chunk in iter(lambda: f.read(4096), b""):
                    sha256.update(chunk)
            calc_hash = sha256.hexdigest()
        """
        sha256 = hashlib.sha256()
        with open(filepath, "rb") as f:
            for chunk in iter(lambda: f.read(4096), b""):
                sha256.update(chunk)
        return sha256.hexdigest()

    @staticmethod
    def sha256_of_bytes(data):
        """Compute SHA256 hex digest of a bytes buffer.

        Original logic: ota_agent.py lines 283-284
            sha = hashlib.sha256(v2_data).hexdigest()
        """
        return hashlib.sha256(data).hexdigest()

    def verify_file(self, filepath, expected_hash):
        """Verify file SHA256 against expected hex digest.

        Original logic: downloader.py lines 36-39
        Returns True on match, False on mismatch.
        """
        if expected_hash is None:
            return True
        calc_hash = self.sha256_of_file(filepath)
        return calc_hash == expected_hash

    def verify_bytes(self, data, expected_hash):
        """Verify in-memory data SHA256 against expected hex digest.

        Original logic: ota_agent.py lines 284-286
        Returns True on match, False on mismatch.
        """
        if expected_hash is None:
            return True
        calc_hash = self.sha256_of_bytes(data)
        return calc_hash == expected_hash
