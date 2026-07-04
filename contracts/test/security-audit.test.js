// SPDX-License-Identifier: MIT
const { expect } = require("chai");
const hre = require("hardhat");

describe("AegisDrive Security Audit Tests", function () {
  let deployer, addr1, addr2;
  let firmwareRegistry, entityRegistry, digitalKeyRegistry;
  let v2xTrustRegistry, gatewayEvidenceRegistry, eventAuditLog;
  
  beforeEach(async function () {
    [deployer, addr1, addr2] = await hre.ethers.getSigners();
    
    // 部署所有合约
    const EntityIdentityRegistry = await hre.ethers.getContractFactory("EntityIdentityRegistry");
    entityRegistry = await EntityIdentityRegistry.deploy();
    await entityRegistry.waitForDeployment();
    
    const FirmwareReleaseRegistry = await hre.ethers.getContractFactory("FirmwareReleaseRegistry");
    firmwareRegistry = await FirmwareReleaseRegistry.deploy();
    await firmwareRegistry.waitForDeployment();
    
    const DigitalKeyRegistry = await hre.ethers.getContractFactory("DigitalKeyRegistry");
    digitalKeyRegistry = await DigitalKeyRegistry.deploy();
    await digitalKeyRegistry.waitForDeployment();
    
    const V2XTrustRegistry = await hre.ethers.getContractFactory("V2XTrustRegistry");
    v2xTrustRegistry = await V2XTrustRegistry.deploy();
    await v2xTrustRegistry.waitForDeployment();
    
    const GatewayEvidenceAnchorRegistry = await hre.ethers.getContractFactory("GatewayEvidenceAnchorRegistry");
    gatewayEvidenceRegistry = await GatewayEvidenceAnchorRegistry.deploy();
    await gatewayEvidenceRegistry.waitForDeployment();
    
    const EventAuditLog = await hre.ethers.getContractFactory("EventAuditLog");
    eventAuditLog = await EventAuditLog.deploy();
    await eventAuditLog.waitForDeployment();
  });
  
  describe("✅ [C-01] Fix keccak256 typo in FirmwareReleaseRegistry", function () {
    it("Should allow attestInstall with correct keccak256", async function () {
      // 授予角色
      await firmwareRegistry.grantRole(
        await firmwareRegistry.OTA_PUBLISHER_ROLE(),
        deployer.address
      );
      
      // 发布固件
      await firmwareRegistry.releaseFirmware(
        "FW_TEST_001",
        "1.0.0",
        "OEM_001",
        "a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6",
        "b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1",
        "c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2",
        1000,
        100,
        10,
        "https://example.com/firmware",
        "0.0.0"
      );
      
      // 测试 attestInstall - 如果 keccak256 拼写错误，这里会编译失败
      await expect(
        firmwareRegistry.attestInstall(
          "FW_TEST_001",
          "INSTALLED",
          '{"vehicleId": "VEHICLE_001", "installResult": "SUCCESS"}'
        )
      ).to.not.be.reverted;
      
      console.log("  ✅ [C-01] keccak256 typo fixed - attestInstall works correctly");
    });
  });
  
  describe("✅ [H-01] Reputation bounds check in V2XTrustRegistry", function () {
    it("Should enforce reputation bounds (0-100)", async function () {
      // 授予角色
      await v2xTrustRegistry.grantRole(
        await v2xTrustRegistry.GOVERNANCE_ROLE(),
        deployer.address
      );
      
      // 注册实体
      await v2xTrustRegistry.registerEntity(
        "ENTITY_001",
        "OEM",
        "a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6",
        100,
        100
      );
      
      // 测试：声誉值超过 100 应该失败
      await expect(
        v2xTrustRegistry.updateReputation("ENTITY_001", 101)
      ).to.be.revertedWith("reputation must be 0-100");
      
      // 测试：声誉值为 100 应该成功
      await expect(
        v2xTrustRegistry.updateReputation("ENTITY_001", 100)
      ).to.not.be.reverted;
      
      // 测试：声誉值为 0 应该成功
      await expect(
        v2xTrustRegistry.updateReputation("ENTITY_001", 0)
      ).to.not.be.reverted;
      
      console.log("  ✅ [H-01] Reputation bounds enforced correctly");
    });
  });
  
  describe("✅ [C-03] Pagination and deletion functions", function () {
    beforeEach(async function () {
      // 授予角色
      await firmwareRegistry.grantRole(
        await firmwareRegistry.OTA_PUBLISHER_ROLE(),
        deployer.address
      );
      
      await gatewayEvidenceRegistry.grantRole(
        await gatewayEvidenceRegistry.ANCHOR_WRITER_ROLE(),
        deployer.address
      );
    });
    
    it("Should support pagination for firmware releases", async function () {
      // 发布 5 个固件
      for (let i = 0; i < 5; i++) {
        await firmwareRegistry.releaseFirmware(
          `FW_TEST_${i}`,
          "1.0.0",
          "OEM_001",
          "a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6",
          "b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1",
          "c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2",
          1000,
          100,
          10,
          "https://example.com/firmware",
          "0.0.0"
        );
      }
      
      // 测试：获取总数
      const count = await firmwareRegistry.getReleaseCount();
      expect(count).to.equal(5);
      
      // 测试：分页查询（前 3 个）
      const batch1 = await firmwareRegistry.getReleaseIds(0, 3);
      expect(batch1.length).to.equal(3);
      expect(batch1[0]).to.equal("FW_TEST_0");
      expect(batch1[2]).to.equal("FW_TEST_2");
      
      // 测试：分页查询（剩余 2 个）
      const batch2 = await firmwareRegistry.getReleaseIds(3, 3);
      expect(batch2.length).to.equal(2);
      expect(batch2[0]).to.equal("FW_TEST_3");
      expect(batch2[1]).to.equal("FW_TEST_4");
      
      console.log("  ✅ [C-03] Pagination works correctly for firmware releases");
    });
    
    it("Should support deletion of firmware releases", async function () {
      // 发布固件
      await firmwareRegistry.releaseFirmware(
        "FW_TEST_DELETE",
        "1.0.0",
        "OEM_001",
        "a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6",
        "b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1",
        "c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2",
        1000,
        100,
        10,
        "https://example.com/firmware",
        "0.0.0"
      );
      
      // 删除固件
      await firmwareRegistry.deleteRelease("FW_TEST_DELETE");
      
      // 验证：固件应该被标记为已撤销
      const firmware = await firmwareRegistry.releases("FW_TEST_DELETE");
      expect(firmware.revoked).to.equal(true);
      
      console.log("  ✅ [C-03] Deletion works correctly for firmware releases");
    });
  });
  
  describe("✅ Input validation - string length limits", function () {
    beforeEach(async function () {
      await firmwareRegistry.grantRole(
        await firmwareRegistry.OTA_PUBLISHER_ROLE(),
        deployer.address
      );
    });
    
    it("Should reject firmwareId longer than 64 chars", async function () {
      const longFirmwareId = "A".repeat(65);
      
      await expect(
        firmwareRegistry.releaseFirmware(
          longFirmwareId,
          "1.0.0",
          "OEM_001",
          "a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6",
          "b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1",
          "c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2",
          1000,
          100,
          10,
          "https://example.com/firmware",
          "0.0.0"
        )
      ).to.be.revertedWith("invalid firmware id length");
      
      console.log("  ✅ Input validation: firmwareId length limit enforced");
    });
    
    it("Should reject manifestHash not equal to 64 chars", async function () {
      await expect(
        firmwareRegistry.releaseFirmware(
          "FW_TEST_001",
          "1.0.0",
          "OEM_001",
          "invalid_hash",  // 不是 64 个字符
          "b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1",
          "c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2",
          1000,
          100,
          10,
          "https://example.com/firmware",
          "0.0.0"
        )
      ).to.be.revertedWith("manifest hash must be 64 hex chars");
      
      console.log("  ✅ Input validation: manifestHash format enforced");
    });
    
    it("Should accept valid firmwareId (<= 64 chars)", async function () {
      await expect(
        firmwareRegistry.releaseFirmware(
          "FW_TEST_VALID",
          "1.0.0",
          "OEM_001",
          "a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6",
          "b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1",
          "c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2",
          1000,
          100,
          10,
          "https://example.com/firmware",
          "0.0.0"
        )
      ).to.not.be.reverted;
      
      console.log("  ✅ Input validation: valid firmwareId accepted");
    });
  });
  
  describe("✅ [C-04] Clear BFT confirmation logic in V2XEventEvidenceRegistry", function () {
    let v2xEventRegistry;
    
    beforeEach(async function () {
      const V2XEventEvidenceRegistry = await hre.ethers.getContractFactory("V2XEventEvidenceRegistry");
      v2xEventRegistry = await V2XEventEvidenceRegistry.deploy();
      await v2xEventRegistry.waitForDeployment();
      
      await v2xEventRegistry.grantRole(
        await v2xEventRegistry.ANCHOR_WRITER_ROLE(),
        deployer.address
      );
    });
    
    it("Should validate voteResult and confirmed consistency", async function () {
      // 测试：confirmed=true 但 voteResult="REJECTED" 应该失败
      await expect(
        v2xEventRegistry.recordBftConfirmation(
          "EVENT_001",
          "hash123",
          "ACCIDENT",
          "OEM_001",
          5,
          3,
          "REJECTED",  // 不一致
          true,  // confirmed=true
          "evidence_hash",
          "ATTESTOR_001"
        )
      ).to.be.revertedWith("voteResult must be CONFIRMED when confirmed=true");
      
      // 测试：confirmed=false 但 voteResult="CONFIRMED" 应该失败
      await expect(
        v2xEventRegistry.recordBftConfirmation(
          "EVENT_001",
          "hash123",
          "ACCIDENT",
          "OEM_001",
          5,
          3,
          "CONFIRMED",  // 不一致
          false,  // confirmed=false
          "evidence_hash",
          "ATTESTOR_001"
        )
      ).to.be.revertedWith("voteResult must be REJECTED when confirmed=false");
      
      // 测试：一致的情况应该成功
      await expect(
        v2xEventRegistry.recordBftConfirmation(
          "EVENT_001",
          "hash123",
          "ACCIDENT",
          "OEM_001",
          5,
          3,
          "CONFIRMED",
          true,
          "evidence_hash",
          "ATTESTOR_001"
        )
      ).to.not.be.reverted;
      
      console.log("  ✅ [C-04] BFT confirmation logic validation works correctly");
    });
  });
  
  describe("✅ Access control - role-based permissions", function () {
    it("Should prevent unauthorized users from releasing firmware", async function () {
      // addr1 没有 OTA_PUBLISHER_ROLE
      await expect(
        firmwareRegistry.connect(addr1).releaseFirmware(
          "FW_TEST_001",
          "1.0.0",
          "OEM_001",
          "a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6",
          "b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1",
          "c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2",
          1000,
          100,
          10,
          "https://example.com/firmware",
          "0.0.0"
        )
      ).to.be.revertedWithAccessControl();
      
      console.log("  ✅ Access control: unauthorized users cannot release firmware");
    });
  });
  
  describe("✅ Event emission - indexed parameters", function () {
    beforeEach(async function () {
      await firmwareRegistry.grantRole(
        await firmwareRegistry.OTA_PUBLISHER_ROLE(),
        deployer.address
      );
    });
    
    it("Should emit events with indexed parameters", async function () {
      // 发布固件并捕获事件
      const tx = await firmwareRegistry.releaseFirmware(
        "FW_TEST_EVENT",
        "1.0.0",
        "OEM_001",
        "a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6",
        "b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1",
        "c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2",
        1000,
        100,
        10,
        "https://example.com/firmware",
        "0.0.0"
      );
      
      const receipt = await tx.wait();
      
      // 验证事件被发射
      const event = receipt.logs.find(log => log.fragment && log.fragment.name === "FirmwareReleased");
      expect(event).to.not.be.undefined;
      expect(event.args[0]).to.equal("FW_TEST_EVENT");  // firmwareId (indexed)
      expect(event.args[2]).to.equal("OEM_001");  // publisherId (indexed)
      
      console.log("  ✅ Event emission: indexed parameters work correctly");
    });
  });
});
