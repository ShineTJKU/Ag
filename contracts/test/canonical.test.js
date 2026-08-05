const { expect } = require("chai");
const { ethers } = require("hardhat");

// Pinned reference values from packages/canonical/testdata/trust-event-vector-001.json
// produced by the Go reference implementation (packages/canonical).
const PINNED_CANONICAL_HEX =
  "a76673746174757303687365766572697479026a6576656e745f74797065" +
  "71534554544c454d454e545f524553554c546d65766964656e63655f726f6f74" +
  "58203333333333333333333333333333333333333333333333333333333333333333" +
  "6e736368656d615f76657273696f6e016e74727573745f6576656e745f6964" +
  "58201111111111111111111111111111111111111111111111111111111111111111" +
  "7074727573745f7375626a6563745f69645820222222222222222222222222222222" +
  "2222222222222222222222222222222222";
const PINNED_SHA = "0x231de386da7c6a1acb23a46c53c00e53877471dff8667c21f89dbe283625d640";
const PROFILE = "AEGIS-DETERMINISTIC-CBOR-V1";
const OBJECT_TYPE = "TrustEvent";
const DOMAIN = "AEGIS:TRUST:EVENT:v1";
const ENVELOPE_LEN = 212;

const be32 = (v) => ethers.getBytes(ethers.toBeHex(v, 4));
const be64 = (v) => ethers.getBytes(ethers.toBeHex(v, 8));
const sha256Hex = (bytes) => ethers.sha256(bytes);

describe("V-CANON canonical encoding (Solidity-side reference)", function () {
  it("V-CANON-001: schema_id derivation matches registry", function () {
    // schema_id = SHA256( profile || 0x00 || object_type || 0x00 || be32(version) )
    const pre = ethers.concat([
      ethers.toUtf8Bytes(PROFILE),
      new Uint8Array([0x00]),
      ethers.toUtf8Bytes(OBJECT_TYPE),
      new Uint8Array([0x00]),
      be32(1),
    ]);
    const schemaId = sha256Hex(pre);
    expect(schemaId).to.equal(
      "0x9f225492f8b77c264a9791f13b99c57b99a92410ee3bf45bed4fbbd0b68defc6"
    );
  });

  it("V-CANON-001: envelope digest matches Go reference", function () {
    // H(domain || schema_id || schema_version || algorithm_id || length || bytes)
    const schemaIdPre = ethers.concat([
      ethers.toUtf8Bytes(PROFILE),
      new Uint8Array([0x00]),
      ethers.toUtf8Bytes(OBJECT_TYPE),
      new Uint8Array([0x00]),
      be32(1),
    ]);
    const schemaId = sha256Hex(schemaIdPre);
    const payload = ethers.getBytes("0x" + PINNED_CANONICAL_HEX);
    const preimage = ethers.concat([
      ethers.toUtf8Bytes(DOMAIN),
      schemaId,
      be64(1), // schema_version
      be64(1), // algorithm_id (SHA-256)
      be64(ENVELOPE_LEN), // length of payload
      payload,
    ]);
    const digest = sha256Hex(preimage);
    expect(digest).to.equal(PINNED_SHA);
  });

  it("V-CANON-005: abi.encodePacked collision negative case", function () {
    // Classic encodePacked ambiguity: ("A","BC") vs ("AB","C") hash to the same
    // value because boundaries are not length-prefixed. The canonical CBOR /
    // abi.encode profile forbids unbounded encodePacked for this reason.
    const a = ethers.sha256(ethers.concat([ethers.toUtf8Bytes("A"), ethers.toUtf8Bytes("BC")]));
    const b = ethers.sha256(ethers.concat([ethers.toUtf8Bytes("AB"), ethers.toUtf8Bytes("C")]));
    expect(a).to.equal(b, "encodePacked collision exists (proves why the profile forbids it)");
    // abi.encode (length-prefixed) does NOT collide:
    const c = ethers.sha256(ethers.concat([ethers.AbiCoder.defaultAbiCoder().encode(["string","string"], ["A","BC"])]));
    const d = ethers.sha256(ethers.concat([ethers.AbiCoder.defaultAbiCoder().encode(["string","string"], ["AB","C"])]));
    expect(c).not.to.equal(d, "abi.encode must be collision-free for distinct boundary splits");
  });
});