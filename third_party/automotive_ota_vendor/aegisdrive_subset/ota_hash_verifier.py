"""
AegisDrive OTA hash verifier — wraps the original automotive_ota hash logic.

Adds AegisDrive-specific verification methods: manifest_hash, package_hash,
merkle_root, and chunk_hash verification.
"""

from third_party.automotive_ota_vendor.original.ota_hash_verifier import OtaHashVerifier


class AegisOtaHashVerifier:
    """AegisDrive hash verifier for OTA artifacts.

    Wraps the original OtaHashVerifier and adds AegisDrive-specific
    hash verification entry points for the artifact packaging format.
    """

    def __init__(self):
        self._verifier = OtaHashVerifier()

    # ---- Delegated: core SHA256 file/buffer verification ----

    def verify_file(self, filepath, expected_hash):
        return self._verifier.verify_file(filepath, expected_hash)

    def verify_bytes(self, data, expected_hash):
        return self._verifier.verify_bytes(data, expected_hash)

    def sha256_of_file(self, filepath):
        return self._verifier.sha256_of_file(filepath)

    def sha256_of_bytes(self, data):
        return self._verifier.sha256_of_bytes(data)

    # ---- AegisDrive-specific multi-level hashing ----

    def verify_manifest_hash(self, manifest_data, expected_hash):
        """Verify the hash of the OTA manifest payload.

        In AegisDrive, the manifest is signed then hashed, and the hash
        is stored separately for fast integrity checks.
        """
        return self.verify_bytes(manifest_data, expected_hash)

    def verify_package_hash(self, package_path, expected_hash):
        """Verify the full OTA package hash before extraction.

        The package_hash covers the entire compressed artifact.
        """
        return self.verify_file(package_path, expected_hash)

    def verify_merkle_root(self, chunk_hashes, expected_root):
        """Verify that the Merkle root computed from chunk hashes matches.

        Computes a simple Merkle tree: pairwise hash concatenation until
        a single root hash remains, then compares with expected_root.
        """
        if not chunk_hashes:
            return expected_root is None

        import hashlib

        level = [bytes.fromhex(h) if isinstance(h, str) else h for h in chunk_hashes]

        while len(level) > 1:
            next_level = []
            for i in range(0, len(level), 2):
                left = level[i]
                right = level[i + 1] if i + 1 < len(level) else left
                combined = left + right
                next_level.append(hashlib.sha256(combined).digest())
            level = next_level

        computed_root = level[0].hex()
        return computed_root == expected_root

    def verify_chunk_hash(self, chunk_data, expected_hash):
        """Verify a single chunk's hash against the expected value.

        AegisDrive packages firmware in chunks, each with its own hash
        for resumable, verifiable delivery.
        """
        return self.verify_bytes(chunk_data, expected_hash)
