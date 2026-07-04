const { expect } = require("chai");
const { ethers } = require("hardhat");

const ANCHOR_WRITER_ROLE = ethers.keccak256(ethers.toUtf8Bytes("ANCHOR_WRITER_ROLE"));
const OTA_PUBLISHER_ROLE = ethers.keccak256(ethers.toUtf8Bytes("OTA_PUBLISHER_ROLE"));
const GOVERNANCE_ROLE = ethers.keccak256(ethers.toUtf8Bytes("GOVERNANCE_ROLE"));
const DEFAULT_ADMIN_ROLE = ethers.ZeroHash;

async function deployAll() {
  const [deployer, user1, user2] = await ethers.getSigners();

  const factories = {
    entityIdentity: await ethers.getContractFactory("EntityIdentityRegistry"),
    firmwareRelease: await ethers.getContractFactory("FirmwareReleaseRegistry"),
    otaAccessGrant: await ethers.getContractFactory("OtaAccessGrantRegistry"),
    digitalKey: await ethers.getContractFactory("DigitalKeyRegistry"),
    digitalKeyEvidence: await ethers.getContractFactory("DigitalKeyAccessEvidenceRegistry"),
    v2xTrust: await ethers.getContractFactory("V2XTrustRegistry"),
    v2xEvidence: await ethers.getContractFactory("V2XEventEvidenceRegistry"),
    gatewayAnchor: await ethers.getContractFactory("GatewayEvidenceAnchorRegistry"),
    authAudit: await ethers.getContractFactory("AuthorizationAuditRegistry"),
    eventAudit: await ethers.getContractFactory("EventAuditLog"),
  };

  const contracts = {};
  for (const [name, factory] of Object.entries(factories)) {
    contracts[name] = await factory.deploy();
  }

  // Grant roles to deployer so tests can call governed functions
  // Contracts needing GOVERNANCE_ROLE
  for (const name of ["entityIdentity", "otaAccessGrant", "digitalKey", "v2xTrust"]) {
    await contracts[name].grantRole(GOVERNANCE_ROLE, deployer.address);
  }
  // Contracts needing ANCHOR_WRITER_ROLE
  for (const name of ["digitalKeyEvidence", "v2xEvidence", "gatewayAnchor", "authAudit", "eventAudit"]) {
    await contracts[name].grantRole(ANCHOR_WRITER_ROLE, deployer.address);
  }
  // Contracts needing OTA_PUBLISHER_ROLE
  await contracts.firmwareRelease.grantRole(OTA_PUBLISHER_ROLE, deployer.address);

  return { deployer, user1, user2, ...contracts };
}

describe("Contract Security Audit", function () {
  describe("Access Control", function () {
    it("deployer has DEFAULT_ADMIN_ROLE on all contracts", async function () {
      const { deployer, entityIdentity, firmwareRelease, otaAccessGrant, digitalKey, digitalKeyEvidence, v2xTrust, v2xEvidence, gatewayAnchor, authAudit, eventAudit } = await deployAll();
      const all = { entityIdentity, firmwareRelease, otaAccessGrant, digitalKey, digitalKeyEvidence, v2xTrust, v2xEvidence, gatewayAnchor, authAudit, eventAudit };
      for (const [name, c] of Object.entries(all)) {
        expect(await c.hasRole(DEFAULT_ADMIN_ROLE, deployer.address), `${name}: deployer should have DEFAULT_ADMIN_ROLE`).to.be.true;
      }
    });

    it("deployer can grant roles", async function () {
      const { deployer, user1, authAudit } = await deployAll();
      await authAudit.grantRole(ANCHOR_WRITER_ROLE, user1.address);
      expect(await authAudit.hasRole(ANCHOR_WRITER_ROLE, user1.address)).to.be.true;
    });

    it("unauthorized user cannot call write functions", async function () {
      const { user1, authAudit, eventAudit, digitalKey, otaAccessGrant, firmwareRelease, entityIdentity, v2xTrust, gatewayAnchor } = await deployAll();

      await expect(authAudit.connect(user1).recordAuthorizationAudit("AUDIT_001", "SUBJ_001", "domain", "action", "result"))
        .to.be.revertedWithCustomError(authAudit, "AccessControlUnauthorizedAccount");

      await expect(eventAudit.connect(user1).recordAudit("EVT_001", "module", "action", "OK", "reason", "hash"))
        .to.be.revertedWithCustomError(eventAudit, "AccessControlUnauthorizedAccount");

      await expect(digitalKey.connect(user1).issueKey("KEY_001", "V_001", "OWNER", "GRANTEE", "perm", "0xpub", 100, 200))
        .to.be.revertedWithCustomError(digitalKey, "AccessControlUnauthorizedAccount");

      await expect(otaAccessGrant.connect(user1).grantAccess("GRANT_001", "FW_001", "V_001", 9999999999))
        .to.be.revertedWithCustomError(otaAccessGrant, "AccessControlUnauthorizedAccount");

      await expect(firmwareRelease.connect(user1).releaseFirmware("FW_001", "1.0", "PUB", "manifestH", "pkgHash", "root", 1000, 256, 4, "uri", "0.1"))
        .to.be.revertedWithCustomError(firmwareRelease, "AccessControlUnauthorizedAccount");

      await expect(entityIdentity.connect(user1).registerEntity("E_001", "VEHICLE", "pkHash", "pkPem", "perms", 100, 200, 50, 0))
        .to.be.revertedWithCustomError(entityIdentity, "AccessControlUnauthorizedAccount");

      await expect(v2xTrust.connect(user1).registerEntity("V2X_001", "RSU", "0xpk"))
        .to.be.revertedWithCustomError(v2xTrust, "AccessControlUnauthorizedAccount");

      await expect(gatewayAnchor.connect(user1).registerBatch("BATCH_001", "root", "prev", "gwHash", "policyHash", 1, 10, 5, "LOW", 1, 10, false, "sigHash"))
        .to.be.revertedWithCustomError(gatewayAnchor, "AccessControlUnauthorizedAccount");
    });

    it("view functions are accessible without role", async function () {
      const { user1, authAudit } = await deployAll();
      const result = await authAudit.connect(user1).getAuditRecord("NONEXISTENT");
      expect(result.auditId).to.equal("");
    });
  });

  describe("Input Validation", function () {
    it("rejects empty strings on write operations", async function () {
      const { authAudit } = await deployAll();
      await expect(
        authAudit.recordAuthorizationAudit("", "SUBJ_001", "domain", "action", "result")
      ).to.be.revertedWith("empty audit id");
    });

    it("rejects empty entityId in EntityIdentityRegistry", async function () {
      const { entityIdentity } = await deployAll();
      await expect(
        entityIdentity.registerEntity("", "VEHICLE", "pkHash", "pkPem", "perms", 100, 200, 50, 0)
      ).to.be.revertedWith("empty entity id");
    });
  });

  describe("No Silent Overwrite", function () {
    it("EntityIdentityRegistry rejects duplicate registration", async function () {
      const { entityIdentity } = await deployAll();
      await entityIdentity.registerEntity("E_DUP", "VEHICLE", "pkHash", "pkPem", "perms", 100, 200, 50, 0);
      await expect(
        entityIdentity.registerEntity("E_DUP", "VEHICLE", "pkHash2", "pkPem2", "perms", 100, 200, 50, 0)
      ).to.be.revertedWith("entity already registered");
    });

    it("V2XTrustRegistry rejects duplicate registration", async function () {
      const { v2xTrust } = await deployAll();
      await v2xTrust.registerEntity("V2X_DUP", "RSU", "0xpk");
      await expect(
        v2xTrust.registerEntity("V2X_DUP", "RSU", "0xpk2")
      ).to.be.revertedWith("Entity already registered");
    });

    it("DigitalKeyRegistry rejects duplicate key issue", async function () {
      const { digitalKey } = await deployAll();
      await digitalKey.issueKey("KEY_DUP", "V_001", "OWNER", "GRANTEE", "perm", "0xpub", 100, 200);
      await expect(
        digitalKey.issueKey("KEY_DUP", "V_002", "OWNER2", "GRANTEE2", "perm2", "0xpub2", 300, 400)
      ).to.be.revertedWith("key already exists");
    });
  });

  describe("Revoke for Non-existent", function () {
    it("V2XTrustRegistry reverts on revoking non-existent entity", async function () {
      const { v2xTrust } = await deployAll();
      await expect(v2xTrust.revokeEntity("NONEXISTENT", "test reason"))
        .to.be.revertedWith("Entity not found");
    });

    it("DigitalKeyRegistry reverts on revoking non-existent key", async function () {
      const { digitalKey } = await deployAll();
      await expect(digitalKey.revokeKey("NONEXISTENT", "test reason"))
        .to.be.revertedWith("key not found");
    });

    it("OtaAccessGrantRegistry reverts on revoking non-existent grant", async function () {
      const { otaAccessGrant } = await deployAll();
      await expect(otaAccessGrant.revokeAccess("NONEXISTENT", "test reason"))
        .to.be.revertedWith("grant not found");
    });
  });

  describe("rotateKey does not revive revoked entity", function () {
    it("reverts rotateKey on revoked entity", async function () {
      const { entityIdentity } = await deployAll();
      await entityIdentity.registerEntity("E_ROT", "VEHICLE", "pkHash", "pkPem", "perms", 100, 200, 50, 0);
      await entityIdentity.revokeEntity("E_ROT", "revoked for test");

      const identity = await entityIdentity.resolveEntity("E_ROT");
      expect(identity.revoked).to.be.true;

      await expect(entityIdentity.rotateKey("E_ROT", "newPkHash", "newPkPem", 1))
        .to.be.revertedWith("entity is revoked");
    });

    it("rotateKey works on non-revoked entity", async function () {
      const { entityIdentity } = await deployAll();
      await entityIdentity.registerEntity("E_ROT_OK", "VEHICLE", "pkHash", "pkPem", "perms", 100, 200, 50, 0);

      await entityIdentity.rotateKey("E_ROT_OK", "newPkHash", "newPkPem", 1);
      const identity = await entityIdentity.resolveEntity("E_ROT_OK");
      expect(identity.publicKeyHash).to.equal("newPkHash");
      expect(identity.publicKeyPem).to.equal("newPkPem");
      expect(identity.keyVersion).to.equal(1);
      expect(identity.revoked).to.be.false;
    });
  });

  describe("Events", function () {
    it("EntityIdentityRegistry emits EntityRegistered", async function () {
      const { entityIdentity } = await deployAll();
      await expect(entityIdentity.registerEntity("E_EVT", "VEHICLE", "pkHash", "pkPem", "perms", 100, 200, 50, 0))
        .to.emit(entityIdentity, "EntityRegistered")
        .withArgs("E_EVT", "VEHICLE", 0);
    });

    it("V2XTrustRegistry emits EntityRegistered", async function () {
      const { v2xTrust } = await deployAll();
      await expect(v2xTrust.registerEntity("V2X_EVT", "RSU", "0xpk"))
        .to.emit(v2xTrust, "EntityRegistered")
        .withArgs("V2X_EVT", "RSU");
    });

    it("V2XTrustRegistry emits EntityRevoked", async function () {
      const { v2xTrust } = await deployAll();
      await v2xTrust.registerEntity("V2X_REV", "RSU", "0xpk");
      await expect(v2xTrust.revokeEntity("V2X_REV", "test reason"))
        .to.emit(v2xTrust, "EntityRevoked")
        .withArgs("V2X_REV", "test reason");
    });
  });
});
