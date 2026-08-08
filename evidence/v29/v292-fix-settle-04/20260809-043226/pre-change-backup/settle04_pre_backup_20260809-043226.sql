-- MySQL dump 10.13  Distrib 8.4.9, for Linux (x86_64)
--
-- Host: localhost    Database: aegisdrive
-- ------------------------------------------------------
-- Server version	8.4.9

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `evidence_batches`
--

DROP TABLE IF EXISTS `evidence_batches`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `evidence_batches` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `batch_id` varchar(128) NOT NULL,
  `event_count` int NOT NULL DEFAULT '0',
  `status` varchar(32) NOT NULL DEFAULT 'BATCHED',
  `tx_hash` varchar(128) DEFAULT NULL,
  `block_number` bigint DEFAULT NULL,
  `anchor_error` text,
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `anchored_at` datetime DEFAULT NULL,
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  `merkle_root` varchar(128) NOT NULL DEFAULT '',
  `first_event_id` varchar(128) NOT NULL DEFAULT '',
  `last_event_id` varchar(128) NOT NULL DEFAULT '',
  `block_hash` varchar(128) DEFAULT NULL,
  `worker_id` varchar(128) NOT NULL DEFAULT '',
  `retry_count` int NOT NULL DEFAULT '0',
  `next_retry_at` datetime DEFAULT NULL,
  `last_error` text,
  `merkle_levels_json` longtext,
  PRIMARY KEY (`id`),
  UNIQUE KEY `batch_id` (`batch_id`),
  KEY `idx_evidence_batches_status` (`status`)
) ENGINE=InnoDB AUTO_INCREMENT=30 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `evidence_batches`
--

LOCK TABLES `evidence_batches` WRITE;
/*!40000 ALTER TABLE `evidence_batches` DISABLE KEYS */;
INSERT INTO `evidence_batches` VALUES (1,'BATCH-1786209947136062039-evidence-worker',1,'ANCHORED','0xe2ee72171e20568d9e74d7e8891b1b96da7dff7b19a6983865c573e589cd97af',9938,NULL,'2026-08-08 17:25:47','2026-08-08 17:25:49','2026-08-08 17:25:49','f0d540a3032d255a86a30b9c4b5ea6c2fa2d03e9407ca73eacadbc9342ee8dd4','EVID-V2X-VEH-P10-T-ca471326-TE-6e6f8f6d3745c6a0','EVID-V2X-VEH-P10-T-ca471326-TE-6e6f8f6d3745c6a0',NULL,'anchor-worker',0,NULL,NULL,'[[\"f0d540a3032d255a86a30b9c4b5ea6c2fa2d03e9407ca73eacadbc9342ee8dd4\"]]'),(2,'BATCH-1786209949667847689-evidence-worker',1,'ANCHORED','0x64b1f0e3c4e7f9461586604b6f0f0ce68cb6ba4be5e5528384e9c8f103110154',9939,NULL,'2026-08-08 17:25:49','2026-08-08 17:25:52','2026-08-08 17:25:52','58b41c5cd47e201baad5b09ced97847919b1a7557b9817b0229a554547ff4d09','EVID-V2X-VEH-P10-T-ca471326-TE-b429c39881d4cf28','EVID-V2X-VEH-P10-T-ca471326-TE-b429c39881d4cf28',NULL,'anchor-worker',0,NULL,NULL,'[[\"58b41c5cd47e201baad5b09ced97847919b1a7557b9817b0229a554547ff4d09\"]]'),(3,'BATCH-1786209952195497157-evidence-worker',1,'ANCHORED','0x45b3f9f44cf529c444005e54c2ea058827e9a0919513e3e0189a3a2a535cfd6b',9940,NULL,'2026-08-08 17:25:52','2026-08-08 17:25:54','2026-08-08 17:25:54','f505e087ad6e2fa3b5bfda0477fe3aade4be5479e7db1a07dfc2b0737d33e254','EVID-V2X-VEH-P10-T-ca471326-TE-05d20bbb4988e99c','EVID-V2X-VEH-P10-T-ca471326-TE-05d20bbb4988e99c',NULL,'anchor-worker',0,NULL,NULL,'[[\"f505e087ad6e2fa3b5bfda0477fe3aade4be5479e7db1a07dfc2b0737d33e254\"]]'),(4,'BATCH-1786210015568674904-evidence-worker',1,'ANCHORED','0x60c0222686fab737cc29298df20a5c13a4cda86dc8cd4df91d0d9ca4922f1655',9972,NULL,'2026-08-08 17:26:55','2026-08-08 17:26:57','2026-08-08 17:26:57','1bab51a9983844bad64efcdced73fcd426916f2a73c3ac0ed02e3febeaa6992a','EVID-V2X-VEH-P10-T-268a94a8-TE-a37a86b4d7387090','EVID-V2X-VEH-P10-T-268a94a8-TE-a37a86b4d7387090',NULL,'anchor-worker',0,NULL,NULL,'[[\"1bab51a9983844bad64efcdced73fcd426916f2a73c3ac0ed02e3febeaa6992a\"]]'),(5,'BATCH-1786210018093933165-evidence-worker',1,'ANCHORED','0x24037493d1d766b0eeae3a75071996eac44c53f82432c83ad6a2a713273b975c',9973,NULL,'2026-08-08 17:26:58','2026-08-08 17:27:00','2026-08-08 17:27:00','09157fecbe38d578fec752ee70a9868db1cbab26c188bbea2b180fc042b844b0','EVID-V2X-VEH-P10-T-268a94a8-TE-d6d8b16d9ef0b0e0','EVID-V2X-VEH-P10-T-268a94a8-TE-d6d8b16d9ef0b0e0',NULL,'anchor-worker',0,NULL,NULL,'[[\"09157fecbe38d578fec752ee70a9868db1cbab26c188bbea2b180fc042b844b0\"]]'),(6,'BATCH-1786210020621598127-evidence-worker',1,'ANCHORED','0xa33ea6770af3d8748dfd7bad929afedf5826cd1d7ea2ea4c52f31b4717a619d7',9974,NULL,'2026-08-08 17:27:00','2026-08-08 17:27:02','2026-08-08 17:27:02','54baab43aa706907d0932ac2abeb196c3fd3893430ac7fc669efd2a7521684d8','EVID-V2X-VEH-P10-T-268a94a8-TE-5e01f94673285981','EVID-V2X-VEH-P10-T-268a94a8-TE-5e01f94673285981',NULL,'anchor-worker',0,NULL,NULL,'[[\"54baab43aa706907d0932ac2abeb196c3fd3893430ac7fc669efd2a7521684d8\"]]'),(7,'BATCH-1786210299293664937-evidence-worker',1,'ANCHORED','0x0be394cf75348d564cafa9e68752e69ab4fe5c5e65e178a8e42e15937000b591',10114,NULL,'2026-08-08 17:31:39','2026-08-08 17:31:41','2026-08-08 17:31:41','2d0a0a46d932ae2fd477992f0ec68df4b41e061273b0ae8c700381e5529399cb','EVID-V2X-VEH-P10-T-7d4e36b8-TE-7168770de8d30078','EVID-V2X-VEH-P10-T-7d4e36b8-TE-7168770de8d30078',NULL,'anchor-worker',0,NULL,NULL,'[[\"2d0a0a46d932ae2fd477992f0ec68df4b41e061273b0ae8c700381e5529399cb\"]]'),(8,'BATCH-1786210302325746810-evidence-worker',1,'ANCHORED','0x78bd64d794328a36dff2293fae897640e7b9dc3a96b9facf25c4bc812a2ef0b7',10115,NULL,'2026-08-08 17:31:42','2026-08-08 17:31:44','2026-08-08 17:31:44','59dd7ed1967d8f26455dc6b0139500cf97bc35522894a0c180ee01639674b3a3','EVID-V2X-VEH-P10-T-7d4e36b8-TE-56258c7161bd139b','EVID-V2X-VEH-P10-T-7d4e36b8-TE-56258c7161bd139b',NULL,'anchor-worker',0,NULL,NULL,'[[\"59dd7ed1967d8f26455dc6b0139500cf97bc35522894a0c180ee01639674b3a3\"]]'),(9,'BATCH-1786210304347867446-evidence-worker',1,'ANCHORED','0xf8f48e0e76d831a39b38aba83a468ba4307597cd19cfd1d06f96a04e7da79f5b',10117,NULL,'2026-08-08 17:31:44','2026-08-08 17:31:47','2026-08-08 17:31:47','37c9c1601bc6c5fdb00ba278720febe011f95982cf396138bb3a2320a21ed5b2','EVID-V2X-VEH-P10-T-7d4e36b8-TE-0f65b0fbb0f37744','EVID-V2X-VEH-P10-T-7d4e36b8-TE-0f65b0fbb0f37744',NULL,'anchor-worker',0,NULL,NULL,'[[\"37c9c1601bc6c5fdb00ba278720febe011f95982cf396138bb3a2320a21ed5b2\"]]'),(10,'BATCH-1786214164271560426-evidence-worker',6,'ANCHORED','0x0942c0e4f220a587846f62d4908b4cd9340e21bdba2535efed21b5a39ec920b3',12046,NULL,'2026-08-08 18:36:04','2026-08-08 18:36:06','2026-08-08 18:36:06','e5366b876a9ac3f719256ebfc355f4c140f7a3e6ea2cab09cdffb7c2c912baa4','119f1b0f820fa820d1f36b837d1765a70f1d0d0126cf0020605036e72aa8b3b9','EVID-V2X-VEH-P10-T-d39b4ba0-TE-cfc29a8d67f8a96f',NULL,'anchor-worker',0,NULL,NULL,'[[\"21de415368457735f6297e7b35a5f76d56d4c5da0f1680f88f8cec1cdff99c26\",\"ff6a8652023e35e3e7bd61e59847cb60258ba76069c727865ccfe97149a2ce5e\",\"7ee9bfd3a5c8c34752931487457a9454dd907e0270688b12a9e108f43701885b\",\"ee78ad87cd234fc70158ae700d1161724af8c4671706c825f1cd4a92ef6ee894\",\"f5b8bef79ef127b8cd8b6168574ef04378ce72a75da13573b258a35cdbae67d7\",\"062732534f63b4bb470976b38480a3384eeed9a25aa17dfae18223521a958f89\"],[\"59e08aff25a8632170c1afea4e9e47c068522204888f3512430c2ce713006ed8\",\"ff3ddb8fd44a5c958d5f8e1e49f58770f384ac77fa8aa76dde0dcde381a18aab\",\"100574f72be329df26c024ac68d0398e5b4cb3b3075779a17a983cec1198a416\"],[\"dcb834d6a85fc959ac0b391a70881c2c575bb0edfa79ff618606b2677aac385a\",\"a13bf68ce1f85c1ba3e51546bef35be61a898a897e18e1ab555defefbb7e610e\"],[\"e5366b876a9ac3f719256ebfc355f4c140f7a3e6ea2cab09cdffb7c2c912baa4\"]]'),(11,'BATCH-1786214195486315165-evidence-worker',1,'ANCHORED','0xf13b295e4536104b747bebe822e4950d82c6c64575fe6ae5b11c1df966a7352c',12062,NULL,'2026-08-08 18:36:35','2026-08-08 18:36:37','2026-08-08 18:36:37','c49cceeeb41fb3ad69d4751bd97423c6c50ed2bc54728ea798086aa45d270697','EVID-V2X-VEH-P10-T-36c37ada-TE-a2ed22a033f25c83','EVID-V2X-VEH-P10-T-36c37ada-TE-a2ed22a033f25c83',NULL,'anchor-worker',0,NULL,NULL,'[[\"c49cceeeb41fb3ad69d4751bd97423c6c50ed2bc54728ea798086aa45d270697\"]]'),(12,'BATCH-1786214200033061718-evidence-worker',1,'ANCHORED','0x7f64773e762ba1ffc000ef51a423ba8b1ab4a18fae59b8fb334f6f588969071a',12064,NULL,'2026-08-08 18:36:40','2026-08-08 18:36:42','2026-08-08 18:36:42','597d25a9667a79352537d8a550c4e4d3f12dc035ce4a9bdf6d6724ecba13b0c1','EVID-V2X-VEH-P10-T-36c37ada-TE-8e08fbaafc69a7a3','EVID-V2X-VEH-P10-T-36c37ada-TE-8e08fbaafc69a7a3',NULL,'anchor-worker',0,NULL,NULL,'[[\"597d25a9667a79352537d8a550c4e4d3f12dc035ce4a9bdf6d6724ecba13b0c1\"]]'),(13,'BATCH-1786214202572850094-evidence-worker',1,'ANCHORED','0x4ed3ffc93b84fc905d8621c344a46688a11ac7b3f9329388a77773b681d202c5',12066,NULL,'2026-08-08 18:36:42','2026-08-08 18:36:45','2026-08-08 18:36:45','523db3b788494ba7ce2e1c828c0f641002f513d110bc666141a1c88828eab08d','EVID-V2X-VEH-P10-T-36c37ada-TE-148236b12fa65e45','EVID-V2X-VEH-P10-T-36c37ada-TE-148236b12fa65e45',NULL,'anchor-worker',0,NULL,NULL,'[[\"523db3b788494ba7ce2e1c828c0f641002f513d110bc666141a1c88828eab08d\"]]'),(14,'BATCH-1786214251891203126-evidence-worker',1,'ANCHORED','0x906b228bce8175d5a8a3d5fca5314323a035f1b32173444b85fb2b7c13bee02b',12090,NULL,'2026-08-08 18:37:31','2026-08-08 18:37:34','2026-08-08 18:37:34','0010338cabfafef287ba616f983ec4749778b324bc106d7e5de813d7de07fff5','EVID-V2X-VEH-P10-T-e8907b9f-TE-490a480032fa3c13','EVID-V2X-VEH-P10-T-e8907b9f-TE-490a480032fa3c13',NULL,'anchor-worker',0,NULL,NULL,'[[\"0010338cabfafef287ba616f983ec4749778b324bc106d7e5de813d7de07fff5\"]]'),(15,'BATCH-1786214254921882503-evidence-worker',1,'ANCHORED','0x48d8cd75757edae7518d656eecb375ae52210b5c39fd3837ed7a791e75acb8b0',12092,NULL,'2026-08-08 18:37:34','2026-08-08 18:37:37','2026-08-08 18:37:37','01e98bbea710b383098f3acdfe5c919070f97436b7723817e9cad5b8d21dcd8d','EVID-V2X-VEH-P10-T-e8907b9f-TE-abfc3ca773b1f246','EVID-V2X-VEH-P10-T-e8907b9f-TE-abfc3ca773b1f246',NULL,'anchor-worker',0,NULL,NULL,'[[\"01e98bbea710b383098f3acdfe5c919070f97436b7723817e9cad5b8d21dcd8d\"]]'),(16,'BATCH-1786214257449733165-evidence-worker',1,'ANCHORED','0xbef89668aabc10549e602788a7caea215fad59a0ee0fcab9a32fadb75e91657a',12093,NULL,'2026-08-08 18:37:37','2026-08-08 18:37:39','2026-08-08 18:37:39','701f3b2e38377e2cc376e606b6333cf23e31ae859f7a8524b6df70d6f80aeb05','EVID-V2X-VEH-P10-T-e8907b9f-TE-4cf8effa7b6b3ebe','EVID-V2X-VEH-P10-T-e8907b9f-TE-4cf8effa7b6b3ebe',NULL,'anchor-worker',0,NULL,NULL,'[[\"701f3b2e38377e2cc376e606b6333cf23e31ae859f7a8524b6df70d6f80aeb05\"]]'),(17,'BATCH-1786214291673413118-evidence-worker',1,'ANCHORED','0x4813104c8ca0ff05f86b1e6660258c469f0f6b6b8dc7e4576293b80698cb9869',12110,NULL,'2026-08-08 18:38:11','2026-08-08 18:38:14','2026-08-08 18:38:14','4ad90eaa979eabd98be7ada9931869bd31084e9d071c333b57ba193c195cdd4f','EVID-V2X-VEH-P10-T-c26c47ff-TE-e5a686accf300287','EVID-V2X-VEH-P10-T-c26c47ff-TE-e5a686accf300287',NULL,'anchor-worker',0,NULL,NULL,'[[\"4ad90eaa979eabd98be7ada9931869bd31084e9d071c333b57ba193c195cdd4f\"]]'),(18,'BATCH-1786214296208637298-evidence-worker',1,'ANCHORED','0x40a901d4d3c54743042b8afde8cda6304e9a3f333c0a77d169bd8d2b683e23b7',12112,NULL,'2026-08-08 18:38:16','2026-08-08 18:38:18','2026-08-08 18:38:18','a56249206e8f2baeb08b678905a7ac94ea3109b9c6ca7dc73a7296fe03fa4881','EVID-V2X-VEH-P10-T-c26c47ff-TE-685bd09e57ac9fce','EVID-V2X-VEH-P10-T-c26c47ff-TE-685bd09e57ac9fce',NULL,'anchor-worker',0,NULL,NULL,'[[\"a56249206e8f2baeb08b678905a7ac94ea3109b9c6ca7dc73a7296fe03fa4881\"]]'),(19,'BATCH-1786214298734908607-evidence-worker',1,'ANCHORED','0x780782acc9be9998ee5d87b6ff682b4dad8170d24c62095a6be55cb228610534',12114,NULL,'2026-08-08 18:38:18','2026-08-08 18:38:21','2026-08-08 18:38:21','e7833c7e94d244e510640f124f9d40e7bcb86653f3aa335b4d85a38e05e47ef3','EVID-V2X-VEH-P10-T-c26c47ff-TE-7df639698d01ce0c','EVID-V2X-VEH-P10-T-c26c47ff-TE-7df639698d01ce0c',NULL,'anchor-worker',0,NULL,NULL,'[[\"e7833c7e94d244e510640f124f9d40e7bcb86653f3aa335b4d85a38e05e47ef3\"]]'),(20,'BATCH-1786214317360467502-evidence-worker',1,'ANCHORED','0xd27421b1a848683fa5d31d5c1badd7377843fde20f3965d51b9d10af381a3f51',12123,NULL,'2026-08-08 18:38:37','2026-08-08 18:38:39','2026-08-08 18:38:39','39bd598f573b4a68235c16185c3fa90e89e01de8257e23042643fac90e149743','EVID-V2X-VEH-P10-T-57637b84-TE-8f2b1653dd9beb04','EVID-V2X-VEH-P10-T-57637b84-TE-8f2b1653dd9beb04',NULL,'anchor-worker',0,NULL,NULL,'[[\"39bd598f573b4a68235c16185c3fa90e89e01de8257e23042643fac90e149743\"]]'),(21,'BATCH-1786214321403057732-evidence-worker',1,'ANCHORED','0x7004d0f74ad5f7a82e73ecb070f090af8e9cccd2412190f199b9dace13efb4df',12125,NULL,'2026-08-08 18:38:41','2026-08-08 18:38:43','2026-08-08 18:38:43','88057d6a5f3763265ed29c7cfe6c382ef6a59984adb11ab12f7017079f9fa38d','EVID-V2X-VEH-P10-T-57637b84-TE-fd889bd55580b351','EVID-V2X-VEH-P10-T-57637b84-TE-fd889bd55580b351',NULL,'anchor-worker',0,NULL,NULL,'[[\"88057d6a5f3763265ed29c7cfe6c382ef6a59984adb11ab12f7017079f9fa38d\"]]'),(22,'BATCH-1786214323930384967-evidence-worker',1,'ANCHORED','0xef753467c7d146a963a89b52c2c0fb4538db8dc5e5e79ad0c0efa54301e1db46',12126,NULL,'2026-08-08 18:38:43','2026-08-08 18:38:46','2026-08-08 18:38:46','914fc63bd2aee2b35f3f6897f1b3078ad86d69d091480a51faa29fb8bea3a827','EVID-V2X-VEH-P10-T-57637b84-TE-665098e42e595239','EVID-V2X-VEH-P10-T-57637b84-TE-665098e42e595239',NULL,'anchor-worker',0,NULL,NULL,'[[\"914fc63bd2aee2b35f3f6897f1b3078ad86d69d091480a51faa29fb8bea3a827\"]]'),(23,'BATCH-1786214568445000516-evidence-worker',1,'ANCHORED','0xc0331a6e14332440cd371a9f3c7b308e8ea565cfafa2514a4d13677998a6163b',12248,NULL,'2026-08-08 18:42:48','2026-08-08 18:42:50','2026-08-08 18:42:50','dd8b621cd83c682ec8632ebc16b72df2b30288630b7a9311b1ffc47cbf168d6f','EVID-V2X-VEH-P10-T-0580115c-TE-22843a93f81ce738','EVID-V2X-VEH-P10-T-0580115c-TE-22843a93f81ce738',NULL,'anchor-worker',0,NULL,NULL,'[[\"dd8b621cd83c682ec8632ebc16b72df2b30288630b7a9311b1ffc47cbf168d6f\"]]'),(24,'BATCH-1786214572488148445-evidence-worker',1,'ANCHORED','0x6cb69a96842801ffd78171fa7c0d63fcc6c3f828018ec05af139fb950fac257e',12250,NULL,'2026-08-08 18:42:52','2026-08-08 18:42:54','2026-08-08 18:42:54','b970ccdf463b029eb76be459fb79d5d83b4b367816e0176440eb04f0406217a4','EVID-V2X-VEH-P10-T-0580115c-TE-f076ace0e30fa94d','EVID-V2X-VEH-P10-T-0580115c-TE-f076ace0e30fa94d',NULL,'anchor-worker',0,NULL,NULL,'[[\"b970ccdf463b029eb76be459fb79d5d83b4b367816e0176440eb04f0406217a4\"]]'),(25,'BATCH-1786214575017638243-evidence-worker',1,'ANCHORED','0x3f3d0a5a976034f6a2691b68122b979d7275eeb935cc1797440f1586c7137732',12252,NULL,'2026-08-08 18:42:55','2026-08-08 18:42:57','2026-08-08 18:42:57','3a9500c96ac395c941b4db7051f643887761bf5e91a35022161c232f90ae28ba','EVID-V2X-VEH-P10-T-0580115c-TE-2c1b3ed5c7d99ab8','EVID-V2X-VEH-P10-T-0580115c-TE-2c1b3ed5c7d99ab8',NULL,'anchor-worker',0,NULL,NULL,'[[\"3a9500c96ac395c941b4db7051f643887761bf5e91a35022161c232f90ae28ba\"]]'),(26,'BATCH-1786214811986969744-evidence-worker',1,'ANCHORED','0x2db7b1a51c4ac131f33884b6ea28ae0c99a5e98fe4abcd14b3cc1335edb75c01',12370,NULL,'2026-08-08 18:46:51','2026-08-08 18:46:54','2026-08-08 18:46:54','58a9cf6e6abaa4605c5a5ed8a85dadfdd55bcc918f277d244b0000d5a1abf9ea','EVID-V2X-VEH-P10-T-ecadf665-TE-58f7cf355fc2ac1c','EVID-V2X-VEH-P10-T-ecadf665-TE-58f7cf355fc2ac1c',NULL,'anchor-worker',0,NULL,NULL,'[[\"58a9cf6e6abaa4605c5a5ed8a85dadfdd55bcc918f277d244b0000d5a1abf9ea\"]]'),(27,'BATCH-1786214816529661646-evidence-worker',1,'ANCHORED','0x292569448739f2732cde812eb61c21cee2e23a279e34cd92e042667818b71269',12372,NULL,'2026-08-08 18:46:56','2026-08-08 18:46:58','2026-08-08 18:46:58','b68c0647ad0a8a60a185521aa1bb82b524fda8785bce983cd86bccfdd62deb6b','EVID-V2X-VEH-P10-T-ecadf665-TE-8b4b1b1e9dd7d80d','EVID-V2X-VEH-P10-T-ecadf665-TE-8b4b1b1e9dd7d80d',NULL,'anchor-worker',0,NULL,NULL,'[[\"b68c0647ad0a8a60a185521aa1bb82b524fda8785bce983cd86bccfdd62deb6b\"]]'),(28,'BATCH-1786214819060242597-evidence-worker',1,'ANCHORED','0x2ef21e99557c12409ed07732c37989d8bf8a9d4dcc005d51acfea71e946d6e16',12374,NULL,'2026-08-08 18:46:59','2026-08-08 18:47:01','2026-08-08 18:47:01','63110890b490bf8eb4c5ce49a664fdc3fb2cabc4b129853f84d24b470d40bf48','EVID-V2X-VEH-P10-T-ecadf665-TE-7e9d0b7671ba7119','EVID-V2X-VEH-P10-T-ecadf665-TE-7e9d0b7671ba7119',NULL,'anchor-worker',0,NULL,NULL,'[[\"63110890b490bf8eb4c5ce49a664fdc3fb2cabc4b129853f84d24b470d40bf48\"]]'),(29,'BATCH-1786219074962749303-evidence-worker',2,'ANCHORED','0xc61f5635899c02493b13a1fff3341fd136e5f12c5b1e119e49630e2c8224e2e7',8892,NULL,'2026-08-08 19:57:54','2026-08-08 19:57:57','2026-08-08 19:57:57','86b3032929e4f7519f55959ddf64af37425ce6fd9604e22e7812b711f679c78d','SETTLE03-E4712-OTA-LEGIT-1','SETTLE03-E4712-OTA-TAMPER-2',NULL,'anchor-worker',0,NULL,NULL,'[[\"9e8e7ed91502d1787584cdf41439fdf190184ca9af325078570b4736a12c304a\",\"d391b6236bc6b7a88b76a99a06308ee057da5dfb801475b94effbc67ed5f6218\"],[\"86b3032929e4f7519f55959ddf64af37425ce6fd9604e22e7812b711f679c78d\"]]');
/*!40000 ALTER TABLE `evidence_batches` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `evidence_events`
--

DROP TABLE IF EXISTS `evidence_events`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `evidence_events` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `evidence_id` varchar(128) DEFAULT NULL,
  `event_type` varchar(64) DEFAULT NULL,
  `event_hash` varchar(128) DEFAULT NULL,
  `prev_event_hash` varchar(128) DEFAULT NULL,
  `payload_json` text,
  `gateway_id` varchar(128) DEFAULT NULL,
  `vehicle_id` varchar(128) DEFAULT NULL,
  `status` varchar(32) DEFAULT 'CREATED',
  `created_at` datetime DEFAULT CURRENT_TIMESTAMP,
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  `event_id` varchar(128) DEFAULT NULL,
  `seq` int DEFAULT '0',
  `subject_id` varchar(128) DEFAULT NULL,
  `risk_level` varchar(32) DEFAULT NULL,
  `entity_type` varchar(64) DEFAULT NULL,
  `entity_id` varchar(128) DEFAULT NULL,
  `actor` varchar(128) DEFAULT NULL,
  `data` json DEFAULT NULL,
  `previous_hash` varchar(128) DEFAULT NULL,
  `current_hash` varchar(128) DEFAULT NULL,
  `timestamp` datetime DEFAULT CURRENT_TIMESTAMP,
  `anchor_status` varchar(32) DEFAULT 'PENDING',
  `tx_hash` varchar(128) DEFAULT NULL,
  `block_number` bigint DEFAULT NULL,
  `block_hash` varchar(128) DEFAULT NULL,
  `batch_id` varchar(128) DEFAULT NULL,
  `batching_at` datetime DEFAULT NULL,
  `leaf_hash` varchar(64) DEFAULT NULL,
  `merkle_index` int DEFAULT NULL,
  `merkle_proof` text,
  `operation_id` varchar(66) DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `evidence_id` (`evidence_id`),
  UNIQUE KEY `uniq_evidence_events_event_hash` (`event_hash`),
  UNIQUE KEY `uniq_evidence_vehicle_event_hash` (`vehicle_id`,`current_hash`)
) ENGINE=InnoDB AUTO_INCREMENT=49 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `evidence_events`
--

LOCK TABLES `evidence_events` WRITE;
/*!40000 ALTER TABLE `evidence_events` DISABLE KEYS */;
INSERT INTO `evidence_events` VALUES (14,'EVID-V2X-VEH-P10-T-7d4e36b8-TE-7168770de8d30078','V2X_TRUST_EVENT',NULL,NULL,NULL,'GW-P10-T-7d4e36b8','VEH-P10-T-7d4e36b8','CREATED','2026-08-08 17:31:39','2026-08-08 17:31:41','TE-7168770de8d30078',0,'VEH-P10-T-7d4e36b8','HIGH','vehicle','VEH-P10-T-7d4e36b8','GW-P10-T-7d4e36b8','{\"reason\": \"SPOOFING_DETECTED\", \"metadata\": {\"event_id\": \"EV-1786210299167-22fbc551\"}, \"entity_id\": \"VEH-P10-T-7d4e36b8\", \"timestamp\": 1786210299.1983972, \"event_type\": \"V2X_TRUST_EVENT\", \"risk_level\": \"HIGH\", \"reason_code\": \"SPOOFING_DETECTED\", \"score_after\": 35, \"score_delta\": -15, \"score_before\": 50, \"trust_event_id\": \"TE-7168770de8d30078\", \"trust_event_type\": \"spoofing\", \"service_status_after\": \"LIMITED\", \"service_status_before\": \"ACTIVE_WITH_MONITORING\"}',NULL,'ff822cec59d143c9f6c0c6dc43dab706202a7f2201d2bcd8f23663b350935886','2026-08-08 17:31:39','ANCHORED','0x0be394cf75348d564cafa9e68752e69ab4fe5c5e65e178a8e42e15937000b591',10114,'0x7c117c991b09edd13ef439d80ea7eaf03a4b5c6f8c2c98e583627589c5f088b9','BATCH-1786210299293664937-evidence-worker','2026-08-08 17:31:39','2d0a0a46d932ae2fd477992f0ec68df4b41e061273b0ae8c700381e5529399cb',0,'[]',NULL),(15,'EVID-V2X-VEH-P10-T-7d4e36b8-TE-56258c7161bd139b','V2X_TRUST_EVENT',NULL,NULL,NULL,'GW-P10-T-7d4e36b8','VEH-P10-T-7d4e36b8','CREATED','2026-08-08 17:31:42','2026-08-08 17:31:44','TE-56258c7161bd139b',0,'VEH-P10-T-7d4e36b8','HIGH','vehicle','VEH-P10-T-7d4e36b8','GW-P10-T-7d4e36b8','{\"reason\": \"SPOOFING_DETECTED\", \"metadata\": {\"event_id\": \"EV-1786210301739-35e26548\"}, \"entity_id\": \"VEH-P10-T-7d4e36b8\", \"timestamp\": 1786210302.2572646, \"event_type\": \"V2X_TRUST_EVENT\", \"risk_level\": \"HIGH\", \"reason_code\": \"SPOOFING_DETECTED\", \"score_after\": 20, \"score_delta\": -15, \"score_before\": 35, \"trust_event_id\": \"TE-56258c7161bd139b\", \"trust_event_type\": \"spoofing\", \"service_status_after\": \"LIMITED\", \"service_status_before\": \"LIMITED\"}',NULL,'60ae20d2c4bd87f0bb792790690bb3c6155e3b695ac86f0a873a054da2fd6147','2026-08-08 17:31:42','ANCHORED','0x78bd64d794328a36dff2293fae897640e7b9dc3a96b9facf25c4bc812a2ef0b7',10115,'0xdd67c72e421f4f34c799b4656e1189e1ed8dbc2281c067af5777dd113bdbf085','BATCH-1786210302325746810-evidence-worker','2026-08-08 17:31:42','59dd7ed1967d8f26455dc6b0139500cf97bc35522894a0c180ee01639674b3a3',0,'[]',NULL),(16,'EVID-V2X-VEH-P10-T-7d4e36b8-TE-0f65b0fbb0f37744','V2X_TRUST_EVENT',NULL,NULL,NULL,'GW-P10-T-7d4e36b8','VEH-P10-T-7d4e36b8','CREATED','2026-08-08 17:31:44','2026-08-08 17:31:47','TE-0f65b0fbb0f37744',0,'VEH-P10-T-7d4e36b8','HIGH','vehicle','VEH-P10-T-7d4e36b8','GW-P10-T-7d4e36b8','{\"reason\": \"SPOOFING_DETECTED\", \"metadata\": {\"event_id\": \"EV-1786210304250-c5c55882\"}, \"entity_id\": \"VEH-P10-T-7d4e36b8\", \"timestamp\": 1786210304.275808, \"event_type\": \"V2X_TRUST_EVENT\", \"risk_level\": \"HIGH\", \"reason_code\": \"SPOOFING_DETECTED\", \"score_after\": 5, \"score_delta\": -15, \"score_before\": 20, \"trust_event_id\": \"TE-0f65b0fbb0f37744\", \"trust_event_type\": \"spoofing\", \"service_status_after\": \"ISOLATED\", \"service_status_before\": \"LIMITED\"}',NULL,'edf89a719c279c7989ad9fafd26028defee840bb8449e647e7959ba0c84d0d81','2026-08-08 17:31:44','ANCHORED','0xf8f48e0e76d831a39b38aba83a468ba4307597cd19cfd1d06f96a04e7da79f5b',10117,'0xa2b05405d4a179a28b6e756f036879d333667f98116a1c038fe5cca56dc33941','BATCH-1786210304347867446-evidence-worker','2026-08-08 17:31:44','37c9c1601bc6c5fdb00ba278720febe011f95982cf396138bb3a2320a21ed5b2',0,'[]',NULL),(23,'119f1b0f820fa820d1f36b837d1765a70f1d0d0126cf0020605036e72aa8b3b9','OTA_EVENT','0x2ae6ab3244f87a4b004a5722fdc7dcd86fd0cffea52d8e4559610722de3ec79e',NULL,'{\"o13_allow\":true,\"o24_allow\":true,\"operation_id\":\"89acaaa3cf839fe71f0c5f00ded5ac8eceec48c1fd2737fbbf788df0fc697381\",\"permit_id\":\"0x0e06338cbac7453530fe420cc153fe618aa7e67ae8df3eb9b7f984315357832b\",\"post_state\":\"05ce204a6c21bf0fa62b3079b2aa0e82c3dcde66f6f011b3f2f8d924048fb34b\",\"receipt_ok\":true,\"settle_result\":\"SETTLED_TRUSTED\",\"settle_state\":\"SETTLED_TRUSTED\"}','ec95203b19aaac5d0dc695411a3c3e9a29f9dc4fe1ad975e73ffae0b701a7e1c','304d3ed506d45d9e152cd9a7880f7e4afd737efd72ee0e9c394317c3f0ca79b0','SETTLED_TRUSTED','2026-08-08 18:10:58','2026-08-08 18:36:06',NULL,0,NULL,NULL,NULL,NULL,NULL,NULL,NULL,NULL,'2026-08-08 18:10:58','ANCHORED','0x0942c0e4f220a587846f62d4908b4cd9340e21bdba2535efed21b5a39ec920b3',12046,'0x1cd0d3d490ede290d81955c8aa8192dc8e965bc592cc0c8b3a1e2569df39fb0c','BATCH-1786214164271560426-evidence-worker','2026-08-08 18:36:04','21de415368457735f6297e7b35a5f76d56d4c5da0f1680f88f8cec1cdff99c26',0,'[{\"sibling_hash\":\"ff6a8652023e35e3e7bd61e59847cb60258ba76069c727865ccfe97149a2ce5e\",\"is_left\":false},{\"sibling_hash\":\"ff3ddb8fd44a5c958d5f8e1e49f58770f384ac77fa8aa76dde0dcde381a18aab\",\"is_left\":false},{\"sibling_hash\":\"a13bf68ce1f85c1ba3e51546bef35be61a898a897e18e1ab555defefbb7e610e\",\"is_left\":false}]','89acaaa3cf839fe71f0c5f00ded5ac8eceec48c1fd2737fbbf788df0fc697381'),(24,'489862dcce1ec1115e5afc8b8a992cf4dff9822fb14e2fc8fcd3519eaaf17aa4','OTA_EVENT','0xc6bfae04c18fef3f308145b7e5828ac6aa6aab80552c0d7d209efc162f82618c',NULL,'{\"o13_allow\":false,\"o24_allow\":false,\"operation_id\":\"2b2fe6060dcbb9cc3fc1c622e80abb3c09871f600d655c90f40d77cfefdcd756\",\"permit_id\":\"0x45234a3c64e7c17b0cfbb8fe31d8f825fba2b2e8933f704f43ca822a00fb141f\",\"post_state\":\"05ce204a6c21bf0fa62b3079b2aa0e82c3dcde66f6f011b3f2f8d924048fb34b\",\"receipt_ok\":false,\"settle_result\":\"SETTLED_UNTRUSTED\",\"settle_state\":\"SETTLED_UNTRUSTED\"}','ec95203b19aaac5d0dc695411a3c3e9a29f9dc4fe1ad975e73ffae0b701a7e1c','304d3ed506d45d9e152cd9a7880f7e4afd737efd72ee0e9c394317c3f0ca79b0','SETTLED_UNTRUSTED','2026-08-08 18:10:59','2026-08-08 18:36:06',NULL,0,NULL,NULL,NULL,NULL,NULL,NULL,NULL,NULL,'2026-08-08 18:10:59','ANCHORED','0x0942c0e4f220a587846f62d4908b4cd9340e21bdba2535efed21b5a39ec920b3',12046,'0x1cd0d3d490ede290d81955c8aa8192dc8e965bc592cc0c8b3a1e2569df39fb0c','BATCH-1786214164271560426-evidence-worker','2026-08-08 18:36:04','ff6a8652023e35e3e7bd61e59847cb60258ba76069c727865ccfe97149a2ce5e',1,'[{\"sibling_hash\":\"21de415368457735f6297e7b35a5f76d56d4c5da0f1680f88f8cec1cdff99c26\",\"is_left\":true},{\"sibling_hash\":\"ff3ddb8fd44a5c958d5f8e1e49f58770f384ac77fa8aa76dde0dcde381a18aab\",\"is_left\":false},{\"sibling_hash\":\"a13bf68ce1f85c1ba3e51546bef35be61a898a897e18e1ab555defefbb7e610e\",\"is_left\":false}]','2b2fe6060dcbb9cc3fc1c622e80abb3c09871f600d655c90f40d77cfefdcd756'),(25,'2d60b993aebf0fa3fc3695b9f8fe1e150e01896383b440e4817bc6f75f6933a9','OTA_EVENT','0x9ecc4ef61b534f5e9d0d930d63beb989be03eda90b20cceb9c67f26354223113',NULL,'{\"o13_allow\":true,\"o24_allow\":true,\"operation_id\":\"1b35390af0219ab973f900c0c6ffdce6a15510dac4163da2d4eb0757ccdd4794\",\"permit_id\":\"0xd08a4755d7a13d36373e81a5d426b96608075b38447d3e64664791ed1213a57a\",\"post_state\":\"6546d1dfdaac35e51eac842d20367e52a82fb55adcadf42ed5aa33789c1759ae\",\"receipt_ok\":false,\"settle_result\":\"SETTLED_UNTRUSTED\",\"settle_state\":\"SETTLED_UNTRUSTED\"}','ec95203b19aaac5d0dc695411a3c3e9a29f9dc4fe1ad975e73ffae0b701a7e1c','304d3ed506d45d9e152cd9a7880f7e4afd737efd72ee0e9c394317c3f0ca79b0','SETTLED_UNTRUSTED','2026-08-08 18:10:59','2026-08-08 18:36:06',NULL,0,NULL,NULL,NULL,NULL,NULL,NULL,NULL,NULL,'2026-08-08 18:10:59','ANCHORED','0x0942c0e4f220a587846f62d4908b4cd9340e21bdba2535efed21b5a39ec920b3',12046,'0x1cd0d3d490ede290d81955c8aa8192dc8e965bc592cc0c8b3a1e2569df39fb0c','BATCH-1786214164271560426-evidence-worker','2026-08-08 18:36:04','7ee9bfd3a5c8c34752931487457a9454dd907e0270688b12a9e108f43701885b',2,'[{\"sibling_hash\":\"ee78ad87cd234fc70158ae700d1161724af8c4671706c825f1cd4a92ef6ee894\",\"is_left\":false},{\"sibling_hash\":\"59e08aff25a8632170c1afea4e9e47c068522204888f3512430c2ce713006ed8\",\"is_left\":true},{\"sibling_hash\":\"a13bf68ce1f85c1ba3e51546bef35be61a898a897e18e1ab555defefbb7e610e\",\"is_left\":false}]','1b35390af0219ab973f900c0c6ffdce6a15510dac4163da2d4eb0757ccdd4794'),(26,'EVID-V2X-VEH-P10-T-d39b4ba0-TE-1d84d6b6d35197ba','V2X_TRUST_EVENT',NULL,NULL,NULL,'GW-P10-T-d39b4ba0','VEH-P10-T-d39b4ba0','CREATED','2026-08-08 18:11:47','2026-08-08 18:36:06','TE-1d84d6b6d35197ba',0,'VEH-P10-T-d39b4ba0','HIGH','vehicle','VEH-P10-T-d39b4ba0','GW-P10-T-d39b4ba0','{\"reason\": \"SPOOFING_DETECTED\", \"metadata\": {\"event_id\": \"EV-1786212707501-f6e68748\"}, \"entity_id\": \"VEH-P10-T-d39b4ba0\", \"timestamp\": 1786212707.5259895, \"event_type\": \"V2X_TRUST_EVENT\", \"risk_level\": \"HIGH\", \"reason_code\": \"SPOOFING_DETECTED\", \"score_after\": 35, \"score_delta\": -15, \"score_before\": 50, \"trust_event_id\": \"TE-1d84d6b6d35197ba\", \"trust_event_type\": \"spoofing\", \"service_status_after\": \"LIMITED\", \"service_status_before\": \"ACTIVE_WITH_MONITORING\"}',NULL,'34168ce92bcafcaaf9d713e51219a8846a65a6863c852e4b2d1d83a6fa59d4fe','2026-08-08 18:11:48','ANCHORED','0x0942c0e4f220a587846f62d4908b4cd9340e21bdba2535efed21b5a39ec920b3',12046,'0x1cd0d3d490ede290d81955c8aa8192dc8e965bc592cc0c8b3a1e2569df39fb0c','BATCH-1786214164271560426-evidence-worker','2026-08-08 18:36:04','ee78ad87cd234fc70158ae700d1161724af8c4671706c825f1cd4a92ef6ee894',3,'[{\"sibling_hash\":\"7ee9bfd3a5c8c34752931487457a9454dd907e0270688b12a9e108f43701885b\",\"is_left\":true},{\"sibling_hash\":\"59e08aff25a8632170c1afea4e9e47c068522204888f3512430c2ce713006ed8\",\"is_left\":true},{\"sibling_hash\":\"a13bf68ce1f85c1ba3e51546bef35be61a898a897e18e1ab555defefbb7e610e\",\"is_left\":false}]',NULL),(27,'EVID-V2X-VEH-P10-T-d39b4ba0-TE-c55f7ce785a45030','V2X_TRUST_EVENT',NULL,NULL,NULL,'GW-P10-T-d39b4ba0','VEH-P10-T-d39b4ba0','CREATED','2026-08-08 18:13:50','2026-08-08 18:36:06','TE-c55f7ce785a45030',0,'VEH-P10-T-d39b4ba0','HIGH','vehicle','VEH-P10-T-d39b4ba0','GW-P10-T-d39b4ba0','{\"reason\": \"SPOOFING_DETECTED\", \"metadata\": {\"event_id\": \"EV-1786212830505-9ed9b9a5\"}, \"entity_id\": \"VEH-P10-T-d39b4ba0\", \"timestamp\": 1786212830.5348234, \"event_type\": \"V2X_TRUST_EVENT\", \"risk_level\": \"HIGH\", \"reason_code\": \"SPOOFING_DETECTED\", \"score_after\": 20, \"score_delta\": -15, \"score_before\": 35, \"trust_event_id\": \"TE-c55f7ce785a45030\", \"trust_event_type\": \"spoofing\", \"service_status_after\": \"LIMITED\", \"service_status_before\": \"LIMITED\"}',NULL,'ff453f65f5cfd45ef7db17d69327a58d6b558d758dc8a78bf9ddbbddc3772ab0','2026-08-08 18:13:51','ANCHORED','0x0942c0e4f220a587846f62d4908b4cd9340e21bdba2535efed21b5a39ec920b3',12046,'0x1cd0d3d490ede290d81955c8aa8192dc8e965bc592cc0c8b3a1e2569df39fb0c','BATCH-1786214164271560426-evidence-worker','2026-08-08 18:36:04','f5b8bef79ef127b8cd8b6168574ef04378ce72a75da13573b258a35cdbae67d7',4,'[{\"sibling_hash\":\"062732534f63b4bb470976b38480a3384eeed9a25aa17dfae18223521a958f89\",\"is_left\":false},{\"sibling_hash\":\"100574f72be329df26c024ac68d0398e5b4cb3b3075779a17a983cec1198a416\",\"is_left\":false},{\"sibling_hash\":\"dcb834d6a85fc959ac0b391a70881c2c575bb0edfa79ff618606b2677aac385a\",\"is_left\":true}]',NULL),(28,'EVID-V2X-VEH-P10-T-d39b4ba0-TE-cfc29a8d67f8a96f','V2X_TRUST_EVENT',NULL,NULL,NULL,'GW-P10-T-d39b4ba0','VEH-P10-T-d39b4ba0','CREATED','2026-08-08 18:13:53','2026-08-08 18:36:06','TE-cfc29a8d67f8a96f',0,'VEH-P10-T-d39b4ba0','HIGH','vehicle','VEH-P10-T-d39b4ba0','GW-P10-T-d39b4ba0','{\"reason\": \"SPOOFING_DETECTED\", \"metadata\": {\"event_id\": \"EV-1786212833015-93d2eb9e\"}, \"entity_id\": \"VEH-P10-T-d39b4ba0\", \"timestamp\": 1786212833.036869, \"event_type\": \"V2X_TRUST_EVENT\", \"risk_level\": \"HIGH\", \"reason_code\": \"SPOOFING_DETECTED\", \"score_after\": 5, \"score_delta\": -15, \"score_before\": 20, \"trust_event_id\": \"TE-cfc29a8d67f8a96f\", \"trust_event_type\": \"spoofing\", \"service_status_after\": \"ISOLATED\", \"service_status_before\": \"LIMITED\"}',NULL,'5c21846fc12297e5af6267327c133f36bec03b420f42d5f7ae1fad32c0d358a5','2026-08-08 18:13:53','ANCHORED','0x0942c0e4f220a587846f62d4908b4cd9340e21bdba2535efed21b5a39ec920b3',12046,'0x1cd0d3d490ede290d81955c8aa8192dc8e965bc592cc0c8b3a1e2569df39fb0c','BATCH-1786214164271560426-evidence-worker','2026-08-08 18:36:04','062732534f63b4bb470976b38480a3384eeed9a25aa17dfae18223521a958f89',5,'[{\"sibling_hash\":\"f5b8bef79ef127b8cd8b6168574ef04378ce72a75da13573b258a35cdbae67d7\",\"is_left\":true},{\"sibling_hash\":\"100574f72be329df26c024ac68d0398e5b4cb3b3075779a17a983cec1198a416\",\"is_left\":false},{\"sibling_hash\":\"dcb834d6a85fc959ac0b391a70881c2c575bb0edfa79ff618606b2677aac385a\",\"is_left\":true}]',NULL),(29,'EVID-V2X-VEH-P10-T-36c37ada-TE-a2ed22a033f25c83','V2X_TRUST_EVENT',NULL,NULL,NULL,'GW-P10-T-36c37ada','VEH-P10-T-36c37ada','CREATED','2026-08-08 18:36:35','2026-08-08 18:36:37','TE-a2ed22a033f25c83',0,'VEH-P10-T-36c37ada','HIGH','vehicle','VEH-P10-T-36c37ada','GW-P10-T-36c37ada','{\"reason\": \"SPOOFING_DETECTED\", \"metadata\": {\"event_id\": \"EV-1786214195334-4d235bae\"}, \"entity_id\": \"VEH-P10-T-36c37ada\", \"timestamp\": 1786214195.3646717, \"event_type\": \"V2X_TRUST_EVENT\", \"risk_level\": \"HIGH\", \"reason_code\": \"SPOOFING_DETECTED\", \"score_after\": 35, \"score_delta\": -15, \"score_before\": 50, \"trust_event_id\": \"TE-a2ed22a033f25c83\", \"trust_event_type\": \"spoofing\", \"service_status_after\": \"LIMITED\", \"service_status_before\": \"ACTIVE_WITH_MONITORING\"}',NULL,'142c84e83c4ef61950ba327e94eb40dd71fb9c142857dfb1a71ec32cff62c387','2026-08-08 18:36:35','ANCHORED','0xf13b295e4536104b747bebe822e4950d82c6c64575fe6ae5b11c1df966a7352c',12062,'0x609fcda3d1c8d3c134d8a8d0d1aadbd568ddbe92bf7c7385204d9c87519e4f41','BATCH-1786214195486315165-evidence-worker','2026-08-08 18:36:35','c49cceeeb41fb3ad69d4751bd97423c6c50ed2bc54728ea798086aa45d270697',0,'[]',NULL),(30,'EVID-V2X-VEH-P10-T-36c37ada-TE-8e08fbaafc69a7a3','V2X_TRUST_EVENT',NULL,NULL,NULL,'GW-P10-T-36c37ada','VEH-P10-T-36c37ada','CREATED','2026-08-08 18:36:39','2026-08-08 18:36:42','TE-8e08fbaafc69a7a3',0,'VEH-P10-T-36c37ada','HIGH','vehicle','VEH-P10-T-36c37ada','GW-P10-T-36c37ada','{\"reason\": \"SPOOFING_DETECTED\", \"metadata\": {\"event_id\": \"EV-1786214199882-f8a45d9b\"}, \"entity_id\": \"VEH-P10-T-36c37ada\", \"timestamp\": 1786214199.913232, \"event_type\": \"V2X_TRUST_EVENT\", \"risk_level\": \"HIGH\", \"reason_code\": \"SPOOFING_DETECTED\", \"score_after\": 20, \"score_delta\": -15, \"score_before\": 35, \"trust_event_id\": \"TE-8e08fbaafc69a7a3\", \"trust_event_type\": \"spoofing\", \"service_status_after\": \"LIMITED\", \"service_status_before\": \"LIMITED\"}',NULL,'909262dbf4a78ff0d89a2cd5a9b420045f555a40ee202d4679de632f72914d1e','2026-08-08 18:36:40','ANCHORED','0x7f64773e762ba1ffc000ef51a423ba8b1ab4a18fae59b8fb334f6f588969071a',12064,'0xdf234c2cc5495d2cbddbface6f4ff94fc346c79baeb67ff70e92720ec5e95138','BATCH-1786214200033061718-evidence-worker','2026-08-08 18:36:40','597d25a9667a79352537d8a550c4e4d3f12dc035ce4a9bdf6d6724ecba13b0c1',0,'[]',NULL),(31,'EVID-V2X-VEH-P10-T-36c37ada-TE-148236b12fa65e45','V2X_TRUST_EVENT',NULL,NULL,NULL,'GW-P10-T-36c37ada','VEH-P10-T-36c37ada','CREATED','2026-08-08 18:36:42','2026-08-08 18:36:45','TE-148236b12fa65e45',0,'VEH-P10-T-36c37ada','HIGH','vehicle','VEH-P10-T-36c37ada','GW-P10-T-36c37ada','{\"reason\": \"SPOOFING_DETECTED\", \"metadata\": {\"event_id\": \"EV-1786214202391-267b073c\"}, \"entity_id\": \"VEH-P10-T-36c37ada\", \"timestamp\": 1786214202.4231217, \"event_type\": \"V2X_TRUST_EVENT\", \"risk_level\": \"HIGH\", \"reason_code\": \"SPOOFING_DETECTED\", \"score_after\": 5, \"score_delta\": -15, \"score_before\": 20, \"trust_event_id\": \"TE-148236b12fa65e45\", \"trust_event_type\": \"spoofing\", \"service_status_after\": \"ISOLATED\", \"service_status_before\": \"LIMITED\"}',NULL,'372c72f19442bcd649a38a519507d397609cc3b9a21e3ff7b54267808304f168','2026-08-08 18:36:42','ANCHORED','0x4ed3ffc93b84fc905d8621c344a46688a11ac7b3f9329388a77773b681d202c5',12066,'0x0d492e93317b3975e56e0e1e4141e40227121b3a6b8118f6cb6ac1c1d6fb29a3','BATCH-1786214202572850094-evidence-worker','2026-08-08 18:36:42','523db3b788494ba7ce2e1c828c0f641002f513d110bc666141a1c88828eab08d',0,'[]',NULL),(32,'EVID-V2X-VEH-P10-T-e8907b9f-TE-490a480032fa3c13','V2X_TRUST_EVENT',NULL,NULL,NULL,'GW-P10-T-e8907b9f','VEH-P10-T-e8907b9f','CREATED','2026-08-08 18:37:31','2026-08-08 18:37:34','TE-490a480032fa3c13',0,'VEH-P10-T-e8907b9f','HIGH','vehicle','VEH-P10-T-e8907b9f','GW-P10-T-e8907b9f','{\"reason\": \"SPOOFING_DETECTED\", \"metadata\": {\"event_id\": \"EV-1786214251841-14cea19b\"}, \"entity_id\": \"VEH-P10-T-e8907b9f\", \"timestamp\": 1786214251.8662934, \"event_type\": \"V2X_TRUST_EVENT\", \"risk_level\": \"HIGH\", \"reason_code\": \"SPOOFING_DETECTED\", \"score_after\": 35, \"score_delta\": -15, \"score_before\": 50, \"trust_event_id\": \"TE-490a480032fa3c13\", \"trust_event_type\": \"spoofing\", \"service_status_after\": \"LIMITED\", \"service_status_before\": \"ACTIVE_WITH_MONITORING\"}',NULL,'2acddf928ab8a7ded7a397b4e9752ecb03e0ee579018651547ad32279c2f00d7','2026-08-08 18:37:32','ANCHORED','0x906b228bce8175d5a8a3d5fca5314323a035f1b32173444b85fb2b7c13bee02b',12090,'0xef4eb3cb459815f5ae05a68ec2f6b89bc5fdddea30a261c3fb6d79971fbfe0c3','BATCH-1786214251891203126-evidence-worker','2026-08-08 18:37:31','0010338cabfafef287ba616f983ec4749778b324bc106d7e5de813d7de07fff5',0,'[]',NULL),(33,'EVID-V2X-VEH-P10-T-e8907b9f-TE-abfc3ca773b1f246','V2X_TRUST_EVENT',NULL,NULL,NULL,'GW-P10-T-e8907b9f','VEH-P10-T-e8907b9f','CREATED','2026-08-08 18:37:34','2026-08-08 18:37:37','TE-abfc3ca773b1f246',0,'VEH-P10-T-e8907b9f','HIGH','vehicle','VEH-P10-T-e8907b9f','GW-P10-T-e8907b9f','{\"reason\": \"SPOOFING_DETECTED\", \"metadata\": {\"event_id\": \"EV-1786214254439-f99784f5\"}, \"entity_id\": \"VEH-P10-T-e8907b9f\", \"timestamp\": 1786214254.4666097, \"event_type\": \"V2X_TRUST_EVENT\", \"risk_level\": \"HIGH\", \"reason_code\": \"SPOOFING_DETECTED\", \"score_after\": 20, \"score_delta\": -15, \"score_before\": 35, \"trust_event_id\": \"TE-abfc3ca773b1f246\", \"trust_event_type\": \"spoofing\", \"service_status_after\": \"LIMITED\", \"service_status_before\": \"LIMITED\"}',NULL,'4251fe0e31fd5cb721cc252e957f4bbd98ffc3b84670d1c130c9110c89d5b0c5','2026-08-08 18:37:34','ANCHORED','0x48d8cd75757edae7518d656eecb375ae52210b5c39fd3837ed7a791e75acb8b0',12092,'0x9ea380a99da942a6fcd19474181578b28a1bfd327986a92b4a4ed3c8212a3a40','BATCH-1786214254921882503-evidence-worker','2026-08-08 18:37:34','01e98bbea710b383098f3acdfe5c919070f97436b7723817e9cad5b8d21dcd8d',0,'[]',NULL),(34,'EVID-V2X-VEH-P10-T-e8907b9f-TE-4cf8effa7b6b3ebe','V2X_TRUST_EVENT',NULL,NULL,NULL,'GW-P10-T-e8907b9f','VEH-P10-T-e8907b9f','CREATED','2026-08-08 18:37:36','2026-08-08 18:37:39','TE-4cf8effa7b6b3ebe',0,'VEH-P10-T-e8907b9f','HIGH','vehicle','VEH-P10-T-e8907b9f','GW-P10-T-e8907b9f','{\"reason\": \"SPOOFING_DETECTED\", \"metadata\": {\"event_id\": \"EV-1786214256949-c7573fd2\"}, \"entity_id\": \"VEH-P10-T-e8907b9f\", \"timestamp\": 1786214256.972742, \"event_type\": \"V2X_TRUST_EVENT\", \"risk_level\": \"HIGH\", \"reason_code\": \"SPOOFING_DETECTED\", \"score_after\": 5, \"score_delta\": -15, \"score_before\": 20, \"trust_event_id\": \"TE-4cf8effa7b6b3ebe\", \"trust_event_type\": \"spoofing\", \"service_status_after\": \"ISOLATED\", \"service_status_before\": \"LIMITED\"}',NULL,'f753229dc2e6366598803904eee7c83759f7c0a764a2a103f2ea3719c7565d0e','2026-08-08 18:37:37','ANCHORED','0xbef89668aabc10549e602788a7caea215fad59a0ee0fcab9a32fadb75e91657a',12093,'0xc59a873bbdb035d4ff61bc4a22a8d7a1fdc9785257841d91276f496826bbd2d4','BATCH-1786214257449733165-evidence-worker','2026-08-08 18:37:37','701f3b2e38377e2cc376e606b6333cf23e31ae859f7a8524b6df70d6f80aeb05',0,'[]',NULL),(35,'EVID-V2X-VEH-P10-T-c26c47ff-TE-e5a686accf300287','V2X_TRUST_EVENT',NULL,NULL,NULL,'GW-P10-T-c26c47ff','VEH-P10-T-c26c47ff','CREATED','2026-08-08 18:38:11','2026-08-08 18:38:14','TE-e5a686accf300287',0,'VEH-P10-T-c26c47ff','HIGH','vehicle','VEH-P10-T-c26c47ff','GW-P10-T-c26c47ff','{\"reason\": \"SPOOFING_DETECTED\", \"metadata\": {\"event_id\": \"EV-1786214291512-ded61b49\"}, \"entity_id\": \"VEH-P10-T-c26c47ff\", \"timestamp\": 1786214291.5367177, \"event_type\": \"V2X_TRUST_EVENT\", \"risk_level\": \"HIGH\", \"reason_code\": \"SPOOFING_DETECTED\", \"score_after\": 35, \"score_delta\": -15, \"score_before\": 50, \"trust_event_id\": \"TE-e5a686accf300287\", \"trust_event_type\": \"spoofing\", \"service_status_after\": \"LIMITED\", \"service_status_before\": \"ACTIVE_WITH_MONITORING\"}',NULL,'b7c3a0e8d9d4e2166ffafc554b6105ef119a873194e487893453d656fbe084e8','2026-08-08 18:38:12','ANCHORED','0x4813104c8ca0ff05f86b1e6660258c469f0f6b6b8dc7e4576293b80698cb9869',12110,'0x07adce866bc2899bd0da63fdc82e81efbe0d75b35ac1fbfda8b5667d43c2957e','BATCH-1786214291673413118-evidence-worker','2026-08-08 18:38:11','4ad90eaa979eabd98be7ada9931869bd31084e9d071c333b57ba193c195cdd4f',0,'[]',NULL),(36,'EVID-V2X-VEH-P10-T-c26c47ff-TE-685bd09e57ac9fce','V2X_TRUST_EVENT',NULL,NULL,NULL,'GW-P10-T-c26c47ff','VEH-P10-T-c26c47ff','CREATED','2026-08-08 18:38:16','2026-08-08 18:38:18','TE-685bd09e57ac9fce',0,'VEH-P10-T-c26c47ff','HIGH','vehicle','VEH-P10-T-c26c47ff','GW-P10-T-c26c47ff','{\"reason\": \"SPOOFING_DETECTED\", \"metadata\": {\"event_id\": \"EV-1786214296113-7ac20774\"}, \"entity_id\": \"VEH-P10-T-c26c47ff\", \"timestamp\": 1786214296.1449406, \"event_type\": \"V2X_TRUST_EVENT\", \"risk_level\": \"HIGH\", \"reason_code\": \"SPOOFING_DETECTED\", \"score_after\": 20, \"score_delta\": -15, \"score_before\": 35, \"trust_event_id\": \"TE-685bd09e57ac9fce\", \"trust_event_type\": \"spoofing\", \"service_status_after\": \"LIMITED\", \"service_status_before\": \"LIMITED\"}',NULL,'c9d4663247e28966f898c1b5e0af0789813268c21a105af2fc5798c4fe1e3345','2026-08-08 18:38:16','ANCHORED','0x40a901d4d3c54743042b8afde8cda6304e9a3f333c0a77d169bd8d2b683e23b7',12112,'0xd4d0394f6aef6bd8a7b1652560e0a5e6eabf163b0150b49adadb6a8820013470','BATCH-1786214296208637298-evidence-worker','2026-08-08 18:38:16','a56249206e8f2baeb08b678905a7ac94ea3109b9c6ca7dc73a7296fe03fa4881',0,'[]',NULL),(37,'EVID-V2X-VEH-P10-T-c26c47ff-TE-7df639698d01ce0c','V2X_TRUST_EVENT',NULL,NULL,NULL,'GW-P10-T-c26c47ff','VEH-P10-T-c26c47ff','CREATED','2026-08-08 18:38:18','2026-08-08 18:38:21','TE-7df639698d01ce0c',0,'VEH-P10-T-c26c47ff','HIGH','vehicle','VEH-P10-T-c26c47ff','GW-P10-T-c26c47ff','{\"reason\": \"SPOOFING_DETECTED\", \"metadata\": {\"event_id\": \"EV-1786214298633-63d7cf7a\"}, \"entity_id\": \"VEH-P10-T-c26c47ff\", \"timestamp\": 1786214298.6575437, \"event_type\": \"V2X_TRUST_EVENT\", \"risk_level\": \"HIGH\", \"reason_code\": \"SPOOFING_DETECTED\", \"score_after\": 5, \"score_delta\": -15, \"score_before\": 20, \"trust_event_id\": \"TE-7df639698d01ce0c\", \"trust_event_type\": \"spoofing\", \"service_status_after\": \"ISOLATED\", \"service_status_before\": \"LIMITED\"}',NULL,'fd38069c33dd6004a3d59cee27236b1abb681d23bdb4fa0deb05c037c1420f21','2026-08-08 18:38:19','ANCHORED','0x780782acc9be9998ee5d87b6ff682b4dad8170d24c62095a6be55cb228610534',12114,'0x33972dec27208af566066582498e6bde01908587c36b97210ce6c91501b77436','BATCH-1786214298734908607-evidence-worker','2026-08-08 18:38:18','e7833c7e94d244e510640f124f9d40e7bcb86653f3aa335b4d85a38e05e47ef3',0,'[]',NULL),(38,'EVID-V2X-VEH-P10-T-57637b84-TE-8f2b1653dd9beb04','V2X_TRUST_EVENT',NULL,NULL,NULL,'GW-P10-T-57637b84','VEH-P10-T-57637b84','CREATED','2026-08-08 18:38:37','2026-08-08 18:38:39','TE-8f2b1653dd9beb04',0,'VEH-P10-T-57637b84','HIGH','vehicle','VEH-P10-T-57637b84','GW-P10-T-57637b84','{\"reason\": \"SPOOFING_DETECTED\", \"metadata\": {\"event_id\": \"EV-1786214316632-f6463b2f\"}, \"entity_id\": \"VEH-P10-T-57637b84\", \"timestamp\": 1786214317.146084, \"event_type\": \"V2X_TRUST_EVENT\", \"risk_level\": \"HIGH\", \"reason_code\": \"SPOOFING_DETECTED\", \"score_after\": 35, \"score_delta\": -15, \"score_before\": 50, \"trust_event_id\": \"TE-8f2b1653dd9beb04\", \"trust_event_type\": \"spoofing\", \"service_status_after\": \"LIMITED\", \"service_status_before\": \"ACTIVE_WITH_MONITORING\"}',NULL,'23296869c41782d83356c515bda95c6cd9bb6693863fb3be1b861f4fb045e764','2026-08-08 18:38:37','ANCHORED','0xd27421b1a848683fa5d31d5c1badd7377843fde20f3965d51b9d10af381a3f51',12123,'0x39dc3733dd0bb35289620c68d7e474631feeaae35cdeec7446bb63d0c788e9a6','BATCH-1786214317360467502-evidence-worker','2026-08-08 18:38:37','39bd598f573b4a68235c16185c3fa90e89e01de8257e23042643fac90e149743',0,'[]',NULL),(39,'EVID-V2X-VEH-P10-T-57637b84-TE-fd889bd55580b351','V2X_TRUST_EVENT',NULL,NULL,NULL,'GW-P10-T-57637b84','VEH-P10-T-57637b84','CREATED','2026-08-08 18:38:41','2026-08-08 18:38:43','TE-fd889bd55580b351',0,'VEH-P10-T-57637b84','HIGH','vehicle','VEH-P10-T-57637b84','GW-P10-T-57637b84','{\"reason\": \"SPOOFING_DETECTED\", \"metadata\": {\"event_id\": \"EV-1786214321200-8cc8f15e\"}, \"entity_id\": \"VEH-P10-T-57637b84\", \"timestamp\": 1786214321.2264228, \"event_type\": \"V2X_TRUST_EVENT\", \"risk_level\": \"HIGH\", \"reason_code\": \"SPOOFING_DETECTED\", \"score_after\": 20, \"score_delta\": -15, \"score_before\": 35, \"trust_event_id\": \"TE-fd889bd55580b351\", \"trust_event_type\": \"spoofing\", \"service_status_after\": \"LIMITED\", \"service_status_before\": \"LIMITED\"}',NULL,'b7a4d532fbc132be7a65502ead9ca3a405a721598d08f99898220fb5a970a6ee','2026-08-08 18:38:41','ANCHORED','0x7004d0f74ad5f7a82e73ecb070f090af8e9cccd2412190f199b9dace13efb4df',12125,'0xef46665c91733cade780182386e82d25af3e624f33b433bb63ea62069748b146','BATCH-1786214321403057732-evidence-worker','2026-08-08 18:38:41','88057d6a5f3763265ed29c7cfe6c382ef6a59984adb11ab12f7017079f9fa38d',0,'[]',NULL),(40,'EVID-V2X-VEH-P10-T-57637b84-TE-665098e42e595239','V2X_TRUST_EVENT',NULL,NULL,NULL,'GW-P10-T-57637b84','VEH-P10-T-57637b84','CREATED','2026-08-08 18:38:43','2026-08-08 18:38:46','TE-665098e42e595239',0,'VEH-P10-T-57637b84','HIGH','vehicle','VEH-P10-T-57637b84','GW-P10-T-57637b84','{\"reason\": \"SPOOFING_DETECTED\", \"metadata\": {\"event_id\": \"EV-1786214323710-ea38a5e5\"}, \"entity_id\": \"VEH-P10-T-57637b84\", \"timestamp\": 1786214323.7338762, \"event_type\": \"V2X_TRUST_EVENT\", \"risk_level\": \"HIGH\", \"reason_code\": \"SPOOFING_DETECTED\", \"score_after\": 5, \"score_delta\": -15, \"score_before\": 20, \"trust_event_id\": \"TE-665098e42e595239\", \"trust_event_type\": \"spoofing\", \"service_status_after\": \"ISOLATED\", \"service_status_before\": \"LIMITED\"}',NULL,'9913cc6c5c78e1152a4c8a07e7f78173d42575649f7c150cdf0b3985824d8df6','2026-08-08 18:38:44','ANCHORED','0xef753467c7d146a963a89b52c2c0fb4538db8dc5e5e79ad0c0efa54301e1db46',12126,'0xf04e67566794fa83326c829d22f718b224213e04c63a79277c5b7bf66fa10b7f','BATCH-1786214323930384967-evidence-worker','2026-08-08 18:38:43','914fc63bd2aee2b35f3f6897f1b3078ad86d69d091480a51faa29fb8bea3a827',0,'[]',NULL),(41,'EVID-V2X-VEH-P10-T-0580115c-TE-22843a93f81ce738','V2X_TRUST_EVENT',NULL,NULL,NULL,'GW-P10-T-0580115c','VEH-P10-T-0580115c','CREATED','2026-08-08 18:42:48','2026-08-08 18:42:50','TE-22843a93f81ce738',0,'VEH-P10-T-0580115c','HIGH','vehicle','VEH-P10-T-0580115c','GW-P10-T-0580115c','{\"reason\": \"SPOOFING_DETECTED\", \"metadata\": {\"event_id\": \"EV-1786214567795-5005e72f\"}, \"entity_id\": \"VEH-P10-T-0580115c\", \"timestamp\": 1786214568.3138845, \"event_type\": \"V2X_TRUST_EVENT\", \"risk_level\": \"HIGH\", \"reason_code\": \"SPOOFING_DETECTED\", \"score_after\": 35, \"score_delta\": -15, \"score_before\": 50, \"trust_event_id\": \"TE-22843a93f81ce738\", \"trust_event_type\": \"spoofing\", \"service_status_after\": \"LIMITED\", \"service_status_before\": \"ACTIVE_WITH_MONITORING\"}',NULL,'4ffda3b5d08f6ccc2bd89649f57fb09f0245228a5df35e59d6e5e3d51e35cd29','2026-08-08 18:42:48','ANCHORED','0xc0331a6e14332440cd371a9f3c7b308e8ea565cfafa2514a4d13677998a6163b',12248,'0x3590088846fac137a3f4c5cb6e0530e3f4d32b1dd93c33f6e423b3fd6069789f','BATCH-1786214568445000516-evidence-worker','2026-08-08 18:42:48','dd8b621cd83c682ec8632ebc16b72df2b30288630b7a9311b1ffc47cbf168d6f',0,'[]',NULL),(42,'EVID-V2X-VEH-P10-T-0580115c-TE-f076ace0e30fa94d','V2X_TRUST_EVENT',NULL,NULL,NULL,'GW-P10-T-0580115c','VEH-P10-T-0580115c','CREATED','2026-08-08 18:42:52','2026-08-08 18:42:54','TE-f076ace0e30fa94d',0,'VEH-P10-T-0580115c','HIGH','vehicle','VEH-P10-T-0580115c','GW-P10-T-0580115c','{\"reason\": \"SPOOFING_DETECTED\", \"metadata\": {\"event_id\": \"EV-1786214572366-827a5898\"}, \"entity_id\": \"VEH-P10-T-0580115c\", \"timestamp\": 1786214572.389016, \"event_type\": \"V2X_TRUST_EVENT\", \"risk_level\": \"HIGH\", \"reason_code\": \"SPOOFING_DETECTED\", \"score_after\": 20, \"score_delta\": -15, \"score_before\": 35, \"trust_event_id\": \"TE-f076ace0e30fa94d\", \"trust_event_type\": \"spoofing\", \"service_status_after\": \"LIMITED\", \"service_status_before\": \"LIMITED\"}',NULL,'5d02f1ddc0d412bb602beca6191838485d6e72c0696280041164c81ac56621ea','2026-08-08 18:42:52','ANCHORED','0x6cb69a96842801ffd78171fa7c0d63fcc6c3f828018ec05af139fb950fac257e',12250,'0x20925a3dd9166bc5064d55375be827118bd1d3e84ceb536c03400d67d510dc7c','BATCH-1786214572488148445-evidence-worker','2026-08-08 18:42:52','b970ccdf463b029eb76be459fb79d5d83b4b367816e0176440eb04f0406217a4',0,'[]',NULL),(43,'EVID-V2X-VEH-P10-T-0580115c-TE-2c1b3ed5c7d99ab8','V2X_TRUST_EVENT',NULL,NULL,NULL,'GW-P10-T-0580115c','VEH-P10-T-0580115c','CREATED','2026-08-08 18:42:54','2026-08-08 18:42:57','TE-2c1b3ed5c7d99ab8',0,'VEH-P10-T-0580115c','HIGH','vehicle','VEH-P10-T-0580115c','GW-P10-T-0580115c','{\"reason\": \"SPOOFING_DETECTED\", \"metadata\": {\"event_id\": \"EV-1786214574875-b7bc36f2\"}, \"entity_id\": \"VEH-P10-T-0580115c\", \"timestamp\": 1786214574.910319, \"event_type\": \"V2X_TRUST_EVENT\", \"risk_level\": \"HIGH\", \"reason_code\": \"SPOOFING_DETECTED\", \"score_after\": 5, \"score_delta\": -15, \"score_before\": 20, \"trust_event_id\": \"TE-2c1b3ed5c7d99ab8\", \"trust_event_type\": \"spoofing\", \"service_status_after\": \"ISOLATED\", \"service_status_before\": \"LIMITED\"}',NULL,'655672a86202dc64a498f1c84849df033da0d19a6a5b86195727166920dd4f40','2026-08-08 18:42:55','ANCHORED','0x3f3d0a5a976034f6a2691b68122b979d7275eeb935cc1797440f1586c7137732',12252,'0x79f15e138cc07f6a50aecbb42a99013fa915b5eda0de762efd4ad142ac0a2d6b','BATCH-1786214575017638243-evidence-worker','2026-08-08 18:42:55','3a9500c96ac395c941b4db7051f643887761bf5e91a35022161c232f90ae28ba',0,'[]',NULL),(44,'EVID-V2X-VEH-P10-T-ecadf665-TE-58f7cf355fc2ac1c','V2X_TRUST_EVENT',NULL,NULL,NULL,'GW-P10-T-ecadf665','VEH-P10-T-ecadf665','CREATED','2026-08-08 18:46:51','2026-08-08 18:46:54','TE-58f7cf355fc2ac1c',0,'VEH-P10-T-ecadf665','HIGH','vehicle','VEH-P10-T-ecadf665','GW-P10-T-ecadf665','{\"reason\": \"SPOOFING_DETECTED\", \"metadata\": {\"event_id\": \"EV-1786214811878-a35af715\"}, \"entity_id\": \"VEH-P10-T-ecadf665\", \"timestamp\": 1786214811.9050398, \"event_type\": \"V2X_TRUST_EVENT\", \"risk_level\": \"HIGH\", \"reason_code\": \"SPOOFING_DETECTED\", \"score_after\": 35, \"score_delta\": -15, \"score_before\": 50, \"trust_event_id\": \"TE-58f7cf355fc2ac1c\", \"trust_event_type\": \"spoofing\", \"service_status_after\": \"LIMITED\", \"service_status_before\": \"ACTIVE_WITH_MONITORING\"}',NULL,'5e9e9cfa721c23f936d2e45d6597d22c33071ba4da5e34fca4caace8a229c5d3','2026-08-08 18:46:52','ANCHORED','0x2db7b1a51c4ac131f33884b6ea28ae0c99a5e98fe4abcd14b3cc1335edb75c01',12370,'0x72f5bc9d76646bff0112ca6e6a61f1276c293f18a61c4f1816275f81ff1e438e','BATCH-1786214811986969744-evidence-worker','2026-08-08 18:46:51','58a9cf6e6abaa4605c5a5ed8a85dadfdd55bcc918f277d244b0000d5a1abf9ea',0,'[]',NULL),(45,'EVID-V2X-VEH-P10-T-ecadf665-TE-8b4b1b1e9dd7d80d','V2X_TRUST_EVENT',NULL,NULL,NULL,'GW-P10-T-ecadf665','VEH-P10-T-ecadf665','CREATED','2026-08-08 18:46:56','2026-08-08 18:46:58','TE-8b4b1b1e9dd7d80d',0,'VEH-P10-T-ecadf665','HIGH','vehicle','VEH-P10-T-ecadf665','GW-P10-T-ecadf665','{\"reason\": \"SPOOFING_DETECTED\", \"metadata\": {\"event_id\": \"EV-1786214816457-b2107495\"}, \"entity_id\": \"VEH-P10-T-ecadf665\", \"timestamp\": 1786214816.4823694, \"event_type\": \"V2X_TRUST_EVENT\", \"risk_level\": \"HIGH\", \"reason_code\": \"SPOOFING_DETECTED\", \"score_after\": 20, \"score_delta\": -15, \"score_before\": 35, \"trust_event_id\": \"TE-8b4b1b1e9dd7d80d\", \"trust_event_type\": \"spoofing\", \"service_status_after\": \"LIMITED\", \"service_status_before\": \"LIMITED\"}',NULL,'0acf9d754322562a3a6506f032b7eb349dd87afc6c2f054e351a7b73c5f7cd22','2026-08-08 18:46:56','ANCHORED','0x292569448739f2732cde812eb61c21cee2e23a279e34cd92e042667818b71269',12372,'0xb5f88a05488f407873e69e420bacf78d0b677d973614415113de155b0d8e2b0a','BATCH-1786214816529661646-evidence-worker','2026-08-08 18:46:56','b68c0647ad0a8a60a185521aa1bb82b524fda8785bce983cd86bccfdd62deb6b',0,'[]',NULL),(46,'EVID-V2X-VEH-P10-T-ecadf665-TE-7e9d0b7671ba7119','V2X_TRUST_EVENT',NULL,NULL,NULL,'GW-P10-T-ecadf665','VEH-P10-T-ecadf665','CREATED','2026-08-08 18:46:58','2026-08-08 18:47:01','TE-7e9d0b7671ba7119',0,'VEH-P10-T-ecadf665','HIGH','vehicle','VEH-P10-T-ecadf665','GW-P10-T-ecadf665','{\"reason\": \"SPOOFING_DETECTED\", \"metadata\": {\"event_id\": \"EV-1786214818967-69450230\"}, \"entity_id\": \"VEH-P10-T-ecadf665\", \"timestamp\": 1786214818.9904675, \"event_type\": \"V2X_TRUST_EVENT\", \"risk_level\": \"HIGH\", \"reason_code\": \"SPOOFING_DETECTED\", \"score_after\": 5, \"score_delta\": -15, \"score_before\": 20, \"trust_event_id\": \"TE-7e9d0b7671ba7119\", \"trust_event_type\": \"spoofing\", \"service_status_after\": \"ISOLATED\", \"service_status_before\": \"LIMITED\"}',NULL,'79f7220ff1fe0be65f6884c0cd7c2a50d8ce41d465bd575677c27997620b0c5e','2026-08-08 18:46:59','ANCHORED','0x2ef21e99557c12409ed07732c37989d8bf8a9d4dcc005d51acfea71e946d6e16',12374,'0xdbc85b021fedd244f7e49f35ad34b73d0577228d682653746f9a0afbef382347','BATCH-1786214819060242597-evidence-worker','2026-08-08 18:46:59','63110890b490bf8eb4c5ce49a664fdc3fb2cabc4b129853f84d24b470d40bf48',0,'[]',NULL),(47,'SETTLE03-E4712-OTA-LEGIT-1','OTA_EVENT','f36eaa78aeb9b390f78ce52050796e7e6694bdb12c96de2ff8f96a88c89e80ba',NULL,NULL,NULL,NULL,'CREATED','2026-08-08 19:57:54','2026-08-08 19:57:57',NULL,1,'VEHICLE_P0_002','LOW',NULL,NULL,NULL,NULL,NULL,'f36eaa78aeb9b390f78ce52050796e7e6694bdb12c96de2ff8f96a88c89e80ba','2026-08-08 19:57:54','ANCHORED','0xc61f5635899c02493b13a1fff3341fd136e5f12c5b1e119e49630e2c8224e2e7',8892,'0x4aca8cb9bdbdf2f840f5d864f77addca19ecd0411f9aee8fd9bc47c5a19699de','BATCH-1786219074962749303-evidence-worker','2026-08-08 19:57:54','9e8e7ed91502d1787584cdf41439fdf190184ca9af325078570b4736a12c304a',0,'[{\"sibling_hash\":\"d391b6236bc6b7a88b76a99a06308ee057da5dfb801475b94effbc67ed5f6218\",\"is_left\":false}]','ed152b6f403b7d4e83f03bf52402a969589b856c73dac05d98d942481b04a77f'),(48,'SETTLE03-E4712-OTA-TAMPER-2','OTA_TAMPER_CONFLICT','40f22ab2eb5c0d96afaa48a7e6521efed9c538fb507ff3d016d49f89785780ea',NULL,NULL,NULL,NULL,'CREATED','2026-08-08 19:57:54','2026-08-08 19:57:57',NULL,2,'VEHICLE_P0_002','HIGH',NULL,NULL,NULL,NULL,NULL,'40f22ab2eb5c0d96afaa48a7e6521efed9c538fb507ff3d016d49f89785780ea','2026-08-08 19:57:54','ANCHORED','0xc61f5635899c02493b13a1fff3341fd136e5f12c5b1e119e49630e2c8224e2e7',8892,'0x4aca8cb9bdbdf2f840f5d864f77addca19ecd0411f9aee8fd9bc47c5a19699de','BATCH-1786219074962749303-evidence-worker','2026-08-08 19:57:54','d391b6236bc6b7a88b76a99a06308ee057da5dfb801475b94effbc67ed5f6218',1,'[{\"sibling_hash\":\"9e8e7ed91502d1787584cdf41439fdf190184ca9af325078570b4736a12c304a\",\"is_left\":true}]','ed152b6f403b7d4e83f03bf52402a969589b856c73dac05d98d942481b04a77f');
/*!40000 ALTER TABLE `evidence_events` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `evidence_anchors`
--

DROP TABLE IF EXISTS `evidence_anchors`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `evidence_anchors` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `evidence_id` varchar(128) DEFAULT NULL,
  `tx_hash` varchar(128) DEFAULT NULL,
  `block_number` bigint DEFAULT NULL,
  `chain_mode` varchar(32) DEFAULT NULL,
  `chain_id` varchar(32) DEFAULT NULL,
  `anchored_at` datetime DEFAULT CURRENT_TIMESTAMP,
  `event_id` varchar(128) DEFAULT NULL,
  `batch_id` varchar(128) DEFAULT NULL,
  `anchor_status` varchar(32) DEFAULT 'PENDING',
  `failure_reason` text,
  `created_at` datetime DEFAULT CURRENT_TIMESTAMP,
  `block_hash` varchar(128) DEFAULT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=45 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `evidence_anchors`
--

LOCK TABLES `evidence_anchors` WRITE;
/*!40000 ALTER TABLE `evidence_anchors` DISABLE KEYS */;
INSERT INTO `evidence_anchors` VALUES (1,NULL,'0xe2ee72171e20568d9e74d7e8891b1b96da7dff7b19a6983865c573e589cd97af',9938,NULL,NULL,'2026-08-08 17:25:49','TE-6e6f8f6d3745c6a0','BATCH-1786209947136062039-evidence-worker','ANCHORED',NULL,'2026-08-08 17:25:49','0x0f253cc860a356d856b665b30f0a6008610776f83070d713a3cfb93d0efccd74'),(2,NULL,'0x64b1f0e3c4e7f9461586604b6f0f0ce68cb6ba4be5e5528384e9c8f103110154',9939,NULL,NULL,'2026-08-08 17:25:52','TE-b429c39881d4cf28','BATCH-1786209949667847689-evidence-worker','ANCHORED',NULL,'2026-08-08 17:25:52','0x8fc549af01e37e61c9c669781a95e5ebda306bfeda9578bb089f6c90f48467cf'),(3,NULL,'0x45b3f9f44cf529c444005e54c2ea058827e9a0919513e3e0189a3a2a535cfd6b',9940,NULL,NULL,'2026-08-08 17:25:54','TE-05d20bbb4988e99c','BATCH-1786209952195497157-evidence-worker','ANCHORED',NULL,'2026-08-08 17:25:54','0x575e373373404682cbc3b6fd17a7823e5ebff393c161f717826242402cb2b257'),(4,NULL,'0x60c0222686fab737cc29298df20a5c13a4cda86dc8cd4df91d0d9ca4922f1655',9972,NULL,NULL,'2026-08-08 17:26:57','TE-a37a86b4d7387090','BATCH-1786210015568674904-evidence-worker','ANCHORED',NULL,'2026-08-08 17:26:57','0x36202094cde669c1391cdd553891074bf00ab8a9e8efcf0dd71d13e11698c29f'),(5,NULL,'0x24037493d1d766b0eeae3a75071996eac44c53f82432c83ad6a2a713273b975c',9973,NULL,NULL,'2026-08-08 17:27:00','TE-d6d8b16d9ef0b0e0','BATCH-1786210018093933165-evidence-worker','ANCHORED',NULL,'2026-08-08 17:27:00','0xd214ef53958956581daa47fea9b115659d761ecd37884aa9d612db1c06464132'),(6,NULL,'0xa33ea6770af3d8748dfd7bad929afedf5826cd1d7ea2ea4c52f31b4717a619d7',9974,NULL,NULL,'2026-08-08 17:27:02','TE-5e01f94673285981','BATCH-1786210020621598127-evidence-worker','ANCHORED',NULL,'2026-08-08 17:27:02','0x06cd49af334ea7da686ae30d13ac33ce44a016732ccfbb637e1502c326cc19a3'),(7,NULL,'0x0be394cf75348d564cafa9e68752e69ab4fe5c5e65e178a8e42e15937000b591',10114,NULL,NULL,'2026-08-08 17:31:41','TE-7168770de8d30078','BATCH-1786210299293664937-evidence-worker','ANCHORED',NULL,'2026-08-08 17:31:41','0x7c117c991b09edd13ef439d80ea7eaf03a4b5c6f8c2c98e583627589c5f088b9'),(8,NULL,'0x78bd64d794328a36dff2293fae897640e7b9dc3a96b9facf25c4bc812a2ef0b7',10115,NULL,NULL,'2026-08-08 17:31:44','TE-56258c7161bd139b','BATCH-1786210302325746810-evidence-worker','ANCHORED',NULL,'2026-08-08 17:31:44','0xdd67c72e421f4f34c799b4656e1189e1ed8dbc2281c067af5777dd113bdbf085'),(9,NULL,'0xf8f48e0e76d831a39b38aba83a468ba4307597cd19cfd1d06f96a04e7da79f5b',10117,NULL,NULL,'2026-08-08 17:31:47','TE-0f65b0fbb0f37744','BATCH-1786210304347867446-evidence-worker','ANCHORED',NULL,'2026-08-08 17:31:47','0xa2b05405d4a179a28b6e756f036879d333667f98116a1c038fe5cca56dc33941'),(10,'119f1b0f820fa820d1f36b837d1765a70f1d0d0126cf0020605036e72aa8b3b9',NULL,NULL,'archived-besu','besu-gb44495','2026-08-08 17:51:03',NULL,NULL,'PENDING','FAKE_ANCHOR_CLEANED: tx not on any live chain (8545/8555), anchor never genuine; original in pre-cleanup-backup','2026-08-08 17:51:03',NULL),(11,'489862dcce1ec1115e5afc8b8a992cf4dff9822fb14e2fc8fcd3519eaaf17aa4',NULL,NULL,'archived-besu','besu-gb44495','2026-08-08 17:51:04',NULL,NULL,'PENDING','FAKE_ANCHOR_CLEANED: tx not on any live chain (8545/8555), anchor never genuine; original in pre-cleanup-backup','2026-08-08 17:51:04',NULL),(12,'2d60b993aebf0fa3fc3695b9f8fe1e150e01896383b440e4817bc6f75f6933a9',NULL,NULL,'archived-besu','besu-gb44495','2026-08-08 17:51:04',NULL,NULL,'PENDING','FAKE_ANCHOR_CLEANED: tx not on any live chain (8545/8555), anchor never genuine; original in pre-cleanup-backup','2026-08-08 17:51:04',NULL),(13,'119f1b0f820fa820d1f36b837d1765a70f1d0d0126cf0020605036e72aa8b3b9',NULL,NULL,'archived-besu','besu-gb44495','2026-08-08 17:54:12',NULL,NULL,'PENDING','FAKE_ANCHOR_CLEANED: tx not on any live chain (8545/8555), anchor never genuine; original in pre-cleanup-backup','2026-08-08 17:54:12',NULL),(14,'489862dcce1ec1115e5afc8b8a992cf4dff9822fb14e2fc8fcd3519eaaf17aa4',NULL,NULL,'archived-besu','besu-gb44495','2026-08-08 17:54:13',NULL,NULL,'PENDING','FAKE_ANCHOR_CLEANED: tx not on any live chain (8545/8555), anchor never genuine; original in pre-cleanup-backup','2026-08-08 17:54:13',NULL),(15,'2d60b993aebf0fa3fc3695b9f8fe1e150e01896383b440e4817bc6f75f6933a9',NULL,NULL,'archived-besu','besu-gb44495','2026-08-08 17:54:13',NULL,NULL,'PENDING','FAKE_ANCHOR_CLEANED: tx not on any live chain (8545/8555), anchor never genuine; original in pre-cleanup-backup','2026-08-08 17:54:13',NULL),(16,'119f1b0f820fa820d1f36b837d1765a70f1d0d0126cf0020605036e72aa8b3b9',NULL,NULL,'archived-besu','besu-gb44495','2026-08-08 18:10:59',NULL,NULL,'PENDING','FAKE_ANCHOR_CLEANED: tx not on any live chain (8545/8555), anchor never genuine; original in pre-cleanup-backup','2026-08-08 18:10:59',NULL),(17,'489862dcce1ec1115e5afc8b8a992cf4dff9822fb14e2fc8fcd3519eaaf17aa4',NULL,NULL,'archived-besu','besu-gb44495','2026-08-08 18:10:59',NULL,NULL,'PENDING','FAKE_ANCHOR_CLEANED: tx not on any live chain (8545/8555), anchor never genuine; original in pre-cleanup-backup','2026-08-08 18:10:59',NULL),(18,'2d60b993aebf0fa3fc3695b9f8fe1e150e01896383b440e4817bc6f75f6933a9',NULL,NULL,'archived-besu','besu-gb44495','2026-08-08 18:10:59',NULL,NULL,'PENDING','FAKE_ANCHOR_CLEANED: tx not on any live chain (8545/8555), anchor never genuine; original in pre-cleanup-backup','2026-08-08 18:10:59',NULL),(19,NULL,'0x0942c0e4f220a587846f62d4908b4cd9340e21bdba2535efed21b5a39ec920b3',12046,NULL,NULL,'2026-08-08 18:36:06','119f1b0f820fa820d1f36b837d1765a70f1d0d0126cf0020605036e72aa8b3b9','BATCH-1786214164271560426-evidence-worker','ANCHORED',NULL,'2026-08-08 18:36:06','0x1cd0d3d490ede290d81955c8aa8192dc8e965bc592cc0c8b3a1e2569df39fb0c'),(20,NULL,'0x0942c0e4f220a587846f62d4908b4cd9340e21bdba2535efed21b5a39ec920b3',12046,NULL,NULL,'2026-08-08 18:36:06','489862dcce1ec1115e5afc8b8a992cf4dff9822fb14e2fc8fcd3519eaaf17aa4','BATCH-1786214164271560426-evidence-worker','ANCHORED',NULL,'2026-08-08 18:36:06','0x1cd0d3d490ede290d81955c8aa8192dc8e965bc592cc0c8b3a1e2569df39fb0c'),(21,NULL,'0x0942c0e4f220a587846f62d4908b4cd9340e21bdba2535efed21b5a39ec920b3',12046,NULL,NULL,'2026-08-08 18:36:06','2d60b993aebf0fa3fc3695b9f8fe1e150e01896383b440e4817bc6f75f6933a9','BATCH-1786214164271560426-evidence-worker','ANCHORED',NULL,'2026-08-08 18:36:06','0x1cd0d3d490ede290d81955c8aa8192dc8e965bc592cc0c8b3a1e2569df39fb0c'),(22,NULL,'0x0942c0e4f220a587846f62d4908b4cd9340e21bdba2535efed21b5a39ec920b3',12046,NULL,NULL,'2026-08-08 18:36:06','TE-1d84d6b6d35197ba','BATCH-1786214164271560426-evidence-worker','ANCHORED',NULL,'2026-08-08 18:36:06','0x1cd0d3d490ede290d81955c8aa8192dc8e965bc592cc0c8b3a1e2569df39fb0c'),(23,NULL,'0x0942c0e4f220a587846f62d4908b4cd9340e21bdba2535efed21b5a39ec920b3',12046,NULL,NULL,'2026-08-08 18:36:06','TE-c55f7ce785a45030','BATCH-1786214164271560426-evidence-worker','ANCHORED',NULL,'2026-08-08 18:36:06','0x1cd0d3d490ede290d81955c8aa8192dc8e965bc592cc0c8b3a1e2569df39fb0c'),(24,NULL,'0x0942c0e4f220a587846f62d4908b4cd9340e21bdba2535efed21b5a39ec920b3',12046,NULL,NULL,'2026-08-08 18:36:06','TE-cfc29a8d67f8a96f','BATCH-1786214164271560426-evidence-worker','ANCHORED',NULL,'2026-08-08 18:36:06','0x1cd0d3d490ede290d81955c8aa8192dc8e965bc592cc0c8b3a1e2569df39fb0c'),(25,NULL,'0xf13b295e4536104b747bebe822e4950d82c6c64575fe6ae5b11c1df966a7352c',12062,NULL,NULL,'2026-08-08 18:36:37','TE-a2ed22a033f25c83','BATCH-1786214195486315165-evidence-worker','ANCHORED',NULL,'2026-08-08 18:36:37','0x609fcda3d1c8d3c134d8a8d0d1aadbd568ddbe92bf7c7385204d9c87519e4f41'),(26,NULL,'0x7f64773e762ba1ffc000ef51a423ba8b1ab4a18fae59b8fb334f6f588969071a',12064,NULL,NULL,'2026-08-08 18:36:42','TE-8e08fbaafc69a7a3','BATCH-1786214200033061718-evidence-worker','ANCHORED',NULL,'2026-08-08 18:36:42','0xdf234c2cc5495d2cbddbface6f4ff94fc346c79baeb67ff70e92720ec5e95138'),(27,NULL,'0x4ed3ffc93b84fc905d8621c344a46688a11ac7b3f9329388a77773b681d202c5',12066,NULL,NULL,'2026-08-08 18:36:45','TE-148236b12fa65e45','BATCH-1786214202572850094-evidence-worker','ANCHORED',NULL,'2026-08-08 18:36:45','0x0d492e93317b3975e56e0e1e4141e40227121b3a6b8118f6cb6ac1c1d6fb29a3'),(28,NULL,'0x906b228bce8175d5a8a3d5fca5314323a035f1b32173444b85fb2b7c13bee02b',12090,NULL,NULL,'2026-08-08 18:37:34','TE-490a480032fa3c13','BATCH-1786214251891203126-evidence-worker','ANCHORED',NULL,'2026-08-08 18:37:34','0xef4eb3cb459815f5ae05a68ec2f6b89bc5fdddea30a261c3fb6d79971fbfe0c3'),(29,NULL,'0x48d8cd75757edae7518d656eecb375ae52210b5c39fd3837ed7a791e75acb8b0',12092,NULL,NULL,'2026-08-08 18:37:37','TE-abfc3ca773b1f246','BATCH-1786214254921882503-evidence-worker','ANCHORED',NULL,'2026-08-08 18:37:37','0x9ea380a99da942a6fcd19474181578b28a1bfd327986a92b4a4ed3c8212a3a40'),(30,NULL,'0xbef89668aabc10549e602788a7caea215fad59a0ee0fcab9a32fadb75e91657a',12093,NULL,NULL,'2026-08-08 18:37:39','TE-4cf8effa7b6b3ebe','BATCH-1786214257449733165-evidence-worker','ANCHORED',NULL,'2026-08-08 18:37:39','0xc59a873bbdb035d4ff61bc4a22a8d7a1fdc9785257841d91276f496826bbd2d4'),(31,NULL,'0x4813104c8ca0ff05f86b1e6660258c469f0f6b6b8dc7e4576293b80698cb9869',12110,NULL,NULL,'2026-08-08 18:38:14','TE-e5a686accf300287','BATCH-1786214291673413118-evidence-worker','ANCHORED',NULL,'2026-08-08 18:38:14','0x07adce866bc2899bd0da63fdc82e81efbe0d75b35ac1fbfda8b5667d43c2957e'),(32,NULL,'0x40a901d4d3c54743042b8afde8cda6304e9a3f333c0a77d169bd8d2b683e23b7',12112,NULL,NULL,'2026-08-08 18:38:18','TE-685bd09e57ac9fce','BATCH-1786214296208637298-evidence-worker','ANCHORED',NULL,'2026-08-08 18:38:18','0xd4d0394f6aef6bd8a7b1652560e0a5e6eabf163b0150b49adadb6a8820013470'),(33,NULL,'0x780782acc9be9998ee5d87b6ff682b4dad8170d24c62095a6be55cb228610534',12114,NULL,NULL,'2026-08-08 18:38:21','TE-7df639698d01ce0c','BATCH-1786214298734908607-evidence-worker','ANCHORED',NULL,'2026-08-08 18:38:21','0x33972dec27208af566066582498e6bde01908587c36b97210ce6c91501b77436'),(34,NULL,'0xd27421b1a848683fa5d31d5c1badd7377843fde20f3965d51b9d10af381a3f51',12123,NULL,NULL,'2026-08-08 18:38:39','TE-8f2b1653dd9beb04','BATCH-1786214317360467502-evidence-worker','ANCHORED',NULL,'2026-08-08 18:38:39','0x39dc3733dd0bb35289620c68d7e474631feeaae35cdeec7446bb63d0c788e9a6'),(35,NULL,'0x7004d0f74ad5f7a82e73ecb070f090af8e9cccd2412190f199b9dace13efb4df',12125,NULL,NULL,'2026-08-08 18:38:43','TE-fd889bd55580b351','BATCH-1786214321403057732-evidence-worker','ANCHORED',NULL,'2026-08-08 18:38:43','0xef46665c91733cade780182386e82d25af3e624f33b433bb63ea62069748b146'),(36,NULL,'0xef753467c7d146a963a89b52c2c0fb4538db8dc5e5e79ad0c0efa54301e1db46',12126,NULL,NULL,'2026-08-08 18:38:46','TE-665098e42e595239','BATCH-1786214323930384967-evidence-worker','ANCHORED',NULL,'2026-08-08 18:38:46','0xf04e67566794fa83326c829d22f718b224213e04c63a79277c5b7bf66fa10b7f'),(37,NULL,'0xc0331a6e14332440cd371a9f3c7b308e8ea565cfafa2514a4d13677998a6163b',12248,NULL,NULL,'2026-08-08 18:42:50','TE-22843a93f81ce738','BATCH-1786214568445000516-evidence-worker','ANCHORED',NULL,'2026-08-08 18:42:50','0x3590088846fac137a3f4c5cb6e0530e3f4d32b1dd93c33f6e423b3fd6069789f'),(38,NULL,'0x6cb69a96842801ffd78171fa7c0d63fcc6c3f828018ec05af139fb950fac257e',12250,NULL,NULL,'2026-08-08 18:42:54','TE-f076ace0e30fa94d','BATCH-1786214572488148445-evidence-worker','ANCHORED',NULL,'2026-08-08 18:42:54','0x20925a3dd9166bc5064d55375be827118bd1d3e84ceb536c03400d67d510dc7c'),(39,NULL,'0x3f3d0a5a976034f6a2691b68122b979d7275eeb935cc1797440f1586c7137732',12252,NULL,NULL,'2026-08-08 18:42:57','TE-2c1b3ed5c7d99ab8','BATCH-1786214575017638243-evidence-worker','ANCHORED',NULL,'2026-08-08 18:42:57','0x79f15e138cc07f6a50aecbb42a99013fa915b5eda0de762efd4ad142ac0a2d6b'),(40,NULL,'0x2db7b1a51c4ac131f33884b6ea28ae0c99a5e98fe4abcd14b3cc1335edb75c01',12370,NULL,NULL,'2026-08-08 18:46:54','TE-58f7cf355fc2ac1c','BATCH-1786214811986969744-evidence-worker','ANCHORED',NULL,'2026-08-08 18:46:54','0x72f5bc9d76646bff0112ca6e6a61f1276c293f18a61c4f1816275f81ff1e438e'),(41,NULL,'0x292569448739f2732cde812eb61c21cee2e23a279e34cd92e042667818b71269',12372,NULL,NULL,'2026-08-08 18:46:59','TE-8b4b1b1e9dd7d80d','BATCH-1786214816529661646-evidence-worker','ANCHORED',NULL,'2026-08-08 18:46:59','0xb5f88a05488f407873e69e420bacf78d0b677d973614415113de155b0d8e2b0a'),(42,NULL,'0x2ef21e99557c12409ed07732c37989d8bf8a9d4dcc005d51acfea71e946d6e16',12374,NULL,NULL,'2026-08-08 18:47:01','TE-7e9d0b7671ba7119','BATCH-1786214819060242597-evidence-worker','ANCHORED',NULL,'2026-08-08 18:47:01','0xdbc85b021fedd244f7e49f35ad34b73d0577228d682653746f9a0afbef382347'),(43,NULL,'0xc61f5635899c02493b13a1fff3341fd136e5f12c5b1e119e49630e2c8224e2e7',8892,NULL,NULL,'2026-08-08 19:57:57','SETTLE03-E4712-OTA-LEGIT-1','BATCH-1786219074962749303-evidence-worker','ANCHORED',NULL,'2026-08-08 19:57:57','0x4aca8cb9bdbdf2f840f5d864f77addca19ecd0411f9aee8fd9bc47c5a19699de'),(44,NULL,'0xc61f5635899c02493b13a1fff3341fd136e5f12c5b1e119e49630e2c8224e2e7',8892,NULL,NULL,'2026-08-08 19:57:57','SETTLE03-E4712-OTA-TAMPER-2','BATCH-1786219074962749303-evidence-worker','ANCHORED',NULL,'2026-08-08 19:57:57','0x4aca8cb9bdbdf2f840f5d864f77addca19ecd0411f9aee8fd9bc47c5a19699de');
/*!40000 ALTER TABLE `evidence_anchors` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `chain_anchors`
--

DROP TABLE IF EXISTS `chain_anchors`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `chain_anchors` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `anchor_type` varchar(32) DEFAULT NULL,
  `subject_id` varchar(128) DEFAULT NULL,
  `chain_mode` varchar(32) DEFAULT NULL,
  `chain_id` varchar(32) DEFAULT NULL,
  `contract_address` varchar(128) DEFAULT NULL,
  `anchor_status` varchar(32) DEFAULT NULL,
  `request_payload_hash` varchar(128) DEFAULT NULL,
  `tx_hash` varchar(128) DEFAULT NULL,
  `block_number` bigint DEFAULT NULL,
  `error_message` text,
  `created_at` datetime DEFAULT CURRENT_TIMESTAMP,
  `block_hash` varchar(128) DEFAULT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=30 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `chain_anchors`
--

LOCK TABLES `chain_anchors` WRITE;
/*!40000 ALTER TABLE `chain_anchors` DISABLE KEYS */;
INSERT INTO `chain_anchors` VALUES (1,'evidence_batch','BATCH-1786209947136062039-evidence-worker','cloudchain','20261209','0x23c294a664e79e9024a5a89d7282757225d4d221','ANCHORED','f0d540a3032d255a86a30b9c4b5ea6c2fa2d03e9407ca73eacadbc9342ee8dd4','0xe2ee72171e20568d9e74d7e8891b1b96da7dff7b19a6983865c573e589cd97af',9938,NULL,'2026-08-08 17:25:49','0x0f253cc860a356d856b665b30f0a6008610776f83070d713a3cfb93d0efccd74'),(2,'evidence_batch','BATCH-1786209949667847689-evidence-worker','cloudchain','20261209','0x23c294a664e79e9024a5a89d7282757225d4d221','ANCHORED','58b41c5cd47e201baad5b09ced97847919b1a7557b9817b0229a554547ff4d09','0x64b1f0e3c4e7f9461586604b6f0f0ce68cb6ba4be5e5528384e9c8f103110154',9939,NULL,'2026-08-08 17:25:52','0x8fc549af01e37e61c9c669781a95e5ebda306bfeda9578bb089f6c90f48467cf'),(3,'evidence_batch','BATCH-1786209952195497157-evidence-worker','cloudchain','20261209','0x23c294a664e79e9024a5a89d7282757225d4d221','ANCHORED','f505e087ad6e2fa3b5bfda0477fe3aade4be5479e7db1a07dfc2b0737d33e254','0x45b3f9f44cf529c444005e54c2ea058827e9a0919513e3e0189a3a2a535cfd6b',9940,NULL,'2026-08-08 17:25:54','0x575e373373404682cbc3b6fd17a7823e5ebff393c161f717826242402cb2b257'),(4,'evidence_batch','BATCH-1786210015568674904-evidence-worker','cloudchain','20261209','0x23c294a664e79e9024a5a89d7282757225d4d221','ANCHORED','1bab51a9983844bad64efcdced73fcd426916f2a73c3ac0ed02e3febeaa6992a','0x60c0222686fab737cc29298df20a5c13a4cda86dc8cd4df91d0d9ca4922f1655',9972,NULL,'2026-08-08 17:26:57','0x36202094cde669c1391cdd553891074bf00ab8a9e8efcf0dd71d13e11698c29f'),(5,'evidence_batch','BATCH-1786210018093933165-evidence-worker','cloudchain','20261209','0x23c294a664e79e9024a5a89d7282757225d4d221','ANCHORED','09157fecbe38d578fec752ee70a9868db1cbab26c188bbea2b180fc042b844b0','0x24037493d1d766b0eeae3a75071996eac44c53f82432c83ad6a2a713273b975c',9973,NULL,'2026-08-08 17:27:00','0xd214ef53958956581daa47fea9b115659d761ecd37884aa9d612db1c06464132'),(6,'evidence_batch','BATCH-1786210020621598127-evidence-worker','cloudchain','20261209','0x23c294a664e79e9024a5a89d7282757225d4d221','ANCHORED','54baab43aa706907d0932ac2abeb196c3fd3893430ac7fc669efd2a7521684d8','0xa33ea6770af3d8748dfd7bad929afedf5826cd1d7ea2ea4c52f31b4717a619d7',9974,NULL,'2026-08-08 17:27:02','0x06cd49af334ea7da686ae30d13ac33ce44a016732ccfbb637e1502c326cc19a3'),(7,'evidence_batch','BATCH-1786210299293664937-evidence-worker','cloudchain','20261209','0x23c294a664e79e9024a5a89d7282757225d4d221','ANCHORED','2d0a0a46d932ae2fd477992f0ec68df4b41e061273b0ae8c700381e5529399cb','0x0be394cf75348d564cafa9e68752e69ab4fe5c5e65e178a8e42e15937000b591',10114,NULL,'2026-08-08 17:31:41','0x7c117c991b09edd13ef439d80ea7eaf03a4b5c6f8c2c98e583627589c5f088b9'),(8,'evidence_batch','BATCH-1786210302325746810-evidence-worker','cloudchain','20261209','0x23c294a664e79e9024a5a89d7282757225d4d221','ANCHORED','59dd7ed1967d8f26455dc6b0139500cf97bc35522894a0c180ee01639674b3a3','0x78bd64d794328a36dff2293fae897640e7b9dc3a96b9facf25c4bc812a2ef0b7',10115,NULL,'2026-08-08 17:31:44','0xdd67c72e421f4f34c799b4656e1189e1ed8dbc2281c067af5777dd113bdbf085'),(9,'evidence_batch','BATCH-1786210304347867446-evidence-worker','cloudchain','20261209','0x23c294a664e79e9024a5a89d7282757225d4d221','ANCHORED','37c9c1601bc6c5fdb00ba278720febe011f95982cf396138bb3a2320a21ed5b2','0xf8f48e0e76d831a39b38aba83a468ba4307597cd19cfd1d06f96a04e7da79f5b',10117,NULL,'2026-08-08 17:31:47','0xa2b05405d4a179a28b6e756f036879d333667f98116a1c038fe5cca56dc33941'),(10,'evidence_batch','BATCH-1786214164271560426-evidence-worker','cloudchain','20261209','0x23c294a664e79e9024a5a89d7282757225d4d221','ANCHORED','e5366b876a9ac3f719256ebfc355f4c140f7a3e6ea2cab09cdffb7c2c912baa4','0x0942c0e4f220a587846f62d4908b4cd9340e21bdba2535efed21b5a39ec920b3',12046,NULL,'2026-08-08 18:36:06','0x1cd0d3d490ede290d81955c8aa8192dc8e965bc592cc0c8b3a1e2569df39fb0c'),(11,'evidence_batch','BATCH-1786214195486315165-evidence-worker','cloudchain','20261209','0x23c294a664e79e9024a5a89d7282757225d4d221','ANCHORED','c49cceeeb41fb3ad69d4751bd97423c6c50ed2bc54728ea798086aa45d270697','0xf13b295e4536104b747bebe822e4950d82c6c64575fe6ae5b11c1df966a7352c',12062,NULL,'2026-08-08 18:36:37','0x609fcda3d1c8d3c134d8a8d0d1aadbd568ddbe92bf7c7385204d9c87519e4f41'),(12,'evidence_batch','BATCH-1786214200033061718-evidence-worker','cloudchain','20261209','0x23c294a664e79e9024a5a89d7282757225d4d221','ANCHORED','597d25a9667a79352537d8a550c4e4d3f12dc035ce4a9bdf6d6724ecba13b0c1','0x7f64773e762ba1ffc000ef51a423ba8b1ab4a18fae59b8fb334f6f588969071a',12064,NULL,'2026-08-08 18:36:42','0xdf234c2cc5495d2cbddbface6f4ff94fc346c79baeb67ff70e92720ec5e95138'),(13,'evidence_batch','BATCH-1786214202572850094-evidence-worker','cloudchain','20261209','0x23c294a664e79e9024a5a89d7282757225d4d221','ANCHORED','523db3b788494ba7ce2e1c828c0f641002f513d110bc666141a1c88828eab08d','0x4ed3ffc93b84fc905d8621c344a46688a11ac7b3f9329388a77773b681d202c5',12066,NULL,'2026-08-08 18:36:45','0x0d492e93317b3975e56e0e1e4141e40227121b3a6b8118f6cb6ac1c1d6fb29a3'),(14,'evidence_batch','BATCH-1786214251891203126-evidence-worker','cloudchain','20261209','0x23c294a664e79e9024a5a89d7282757225d4d221','ANCHORED','0010338cabfafef287ba616f983ec4749778b324bc106d7e5de813d7de07fff5','0x906b228bce8175d5a8a3d5fca5314323a035f1b32173444b85fb2b7c13bee02b',12090,NULL,'2026-08-08 18:37:34','0xef4eb3cb459815f5ae05a68ec2f6b89bc5fdddea30a261c3fb6d79971fbfe0c3'),(15,'evidence_batch','BATCH-1786214254921882503-evidence-worker','cloudchain','20261209','0x23c294a664e79e9024a5a89d7282757225d4d221','ANCHORED','01e98bbea710b383098f3acdfe5c919070f97436b7723817e9cad5b8d21dcd8d','0x48d8cd75757edae7518d656eecb375ae52210b5c39fd3837ed7a791e75acb8b0',12092,NULL,'2026-08-08 18:37:37','0x9ea380a99da942a6fcd19474181578b28a1bfd327986a92b4a4ed3c8212a3a40'),(16,'evidence_batch','BATCH-1786214257449733165-evidence-worker','cloudchain','20261209','0x23c294a664e79e9024a5a89d7282757225d4d221','ANCHORED','701f3b2e38377e2cc376e606b6333cf23e31ae859f7a8524b6df70d6f80aeb05','0xbef89668aabc10549e602788a7caea215fad59a0ee0fcab9a32fadb75e91657a',12093,NULL,'2026-08-08 18:37:39','0xc59a873bbdb035d4ff61bc4a22a8d7a1fdc9785257841d91276f496826bbd2d4'),(17,'evidence_batch','BATCH-1786214291673413118-evidence-worker','cloudchain','20261209','0x23c294a664e79e9024a5a89d7282757225d4d221','ANCHORED','4ad90eaa979eabd98be7ada9931869bd31084e9d071c333b57ba193c195cdd4f','0x4813104c8ca0ff05f86b1e6660258c469f0f6b6b8dc7e4576293b80698cb9869',12110,NULL,'2026-08-08 18:38:14','0x07adce866bc2899bd0da63fdc82e81efbe0d75b35ac1fbfda8b5667d43c2957e'),(18,'evidence_batch','BATCH-1786214296208637298-evidence-worker','cloudchain','20261209','0x23c294a664e79e9024a5a89d7282757225d4d221','ANCHORED','a56249206e8f2baeb08b678905a7ac94ea3109b9c6ca7dc73a7296fe03fa4881','0x40a901d4d3c54743042b8afde8cda6304e9a3f333c0a77d169bd8d2b683e23b7',12112,NULL,'2026-08-08 18:38:18','0xd4d0394f6aef6bd8a7b1652560e0a5e6eabf163b0150b49adadb6a8820013470'),(19,'evidence_batch','BATCH-1786214298734908607-evidence-worker','cloudchain','20261209','0x23c294a664e79e9024a5a89d7282757225d4d221','ANCHORED','e7833c7e94d244e510640f124f9d40e7bcb86653f3aa335b4d85a38e05e47ef3','0x780782acc9be9998ee5d87b6ff682b4dad8170d24c62095a6be55cb228610534',12114,NULL,'2026-08-08 18:38:21','0x33972dec27208af566066582498e6bde01908587c36b97210ce6c91501b77436'),(20,'evidence_batch','BATCH-1786214317360467502-evidence-worker','cloudchain','20261209','0x23c294a664e79e9024a5a89d7282757225d4d221','ANCHORED','39bd598f573b4a68235c16185c3fa90e89e01de8257e23042643fac90e149743','0xd27421b1a848683fa5d31d5c1badd7377843fde20f3965d51b9d10af381a3f51',12123,NULL,'2026-08-08 18:38:39','0x39dc3733dd0bb35289620c68d7e474631feeaae35cdeec7446bb63d0c788e9a6'),(21,'evidence_batch','BATCH-1786214321403057732-evidence-worker','cloudchain','20261209','0x23c294a664e79e9024a5a89d7282757225d4d221','ANCHORED','88057d6a5f3763265ed29c7cfe6c382ef6a59984adb11ab12f7017079f9fa38d','0x7004d0f74ad5f7a82e73ecb070f090af8e9cccd2412190f199b9dace13efb4df',12125,NULL,'2026-08-08 18:38:43','0xef46665c91733cade780182386e82d25af3e624f33b433bb63ea62069748b146'),(22,'evidence_batch','BATCH-1786214323930384967-evidence-worker','cloudchain','20261209','0x23c294a664e79e9024a5a89d7282757225d4d221','ANCHORED','914fc63bd2aee2b35f3f6897f1b3078ad86d69d091480a51faa29fb8bea3a827','0xef753467c7d146a963a89b52c2c0fb4538db8dc5e5e79ad0c0efa54301e1db46',12126,NULL,'2026-08-08 18:38:46','0xf04e67566794fa83326c829d22f718b224213e04c63a79277c5b7bf66fa10b7f'),(23,'evidence_batch','BATCH-1786214568445000516-evidence-worker','cloudchain','20261209','0x23c294a664e79e9024a5a89d7282757225d4d221','ANCHORED','dd8b621cd83c682ec8632ebc16b72df2b30288630b7a9311b1ffc47cbf168d6f','0xc0331a6e14332440cd371a9f3c7b308e8ea565cfafa2514a4d13677998a6163b',12248,NULL,'2026-08-08 18:42:50','0x3590088846fac137a3f4c5cb6e0530e3f4d32b1dd93c33f6e423b3fd6069789f'),(24,'evidence_batch','BATCH-1786214572488148445-evidence-worker','cloudchain','20261209','0x23c294a664e79e9024a5a89d7282757225d4d221','ANCHORED','b970ccdf463b029eb76be459fb79d5d83b4b367816e0176440eb04f0406217a4','0x6cb69a96842801ffd78171fa7c0d63fcc6c3f828018ec05af139fb950fac257e',12250,NULL,'2026-08-08 18:42:54','0x20925a3dd9166bc5064d55375be827118bd1d3e84ceb536c03400d67d510dc7c'),(25,'evidence_batch','BATCH-1786214575017638243-evidence-worker','cloudchain','20261209','0x23c294a664e79e9024a5a89d7282757225d4d221','ANCHORED','3a9500c96ac395c941b4db7051f643887761bf5e91a35022161c232f90ae28ba','0x3f3d0a5a976034f6a2691b68122b979d7275eeb935cc1797440f1586c7137732',12252,NULL,'2026-08-08 18:42:57','0x79f15e138cc07f6a50aecbb42a99013fa915b5eda0de762efd4ad142ac0a2d6b'),(26,'evidence_batch','BATCH-1786214811986969744-evidence-worker','cloudchain','20261209','0x23c294a664e79e9024a5a89d7282757225d4d221','ANCHORED','58a9cf6e6abaa4605c5a5ed8a85dadfdd55bcc918f277d244b0000d5a1abf9ea','0x2db7b1a51c4ac131f33884b6ea28ae0c99a5e98fe4abcd14b3cc1335edb75c01',12370,NULL,'2026-08-08 18:46:54','0x72f5bc9d76646bff0112ca6e6a61f1276c293f18a61c4f1816275f81ff1e438e'),(27,'evidence_batch','BATCH-1786214816529661646-evidence-worker','cloudchain','20261209','0x23c294a664e79e9024a5a89d7282757225d4d221','ANCHORED','b68c0647ad0a8a60a185521aa1bb82b524fda8785bce983cd86bccfdd62deb6b','0x292569448739f2732cde812eb61c21cee2e23a279e34cd92e042667818b71269',12372,NULL,'2026-08-08 18:46:59','0xb5f88a05488f407873e69e420bacf78d0b677d973614415113de155b0d8e2b0a'),(28,'evidence_batch','BATCH-1786214819060242597-evidence-worker','cloudchain','20261209','0x23c294a664e79e9024a5a89d7282757225d4d221','ANCHORED','63110890b490bf8eb4c5ce49a664fdc3fb2cabc4b129853f84d24b470d40bf48','0x2ef21e99557c12409ed07732c37989d8bf8a9d4dcc005d51acfea71e946d6e16',12374,NULL,'2026-08-08 18:47:01','0xdbc85b021fedd244f7e49f35ad34b73d0577228d682653746f9a0afbef382347'),(29,'evidence_batch','BATCH-1786219074962749303-evidence-worker','qbft','20261209','0x23c294a664e79e9024a5a89d7282757225d4d221','ANCHORED','86b3032929e4f7519f55959ddf64af37425ce6fd9604e22e7812b711f679c78d','0xc61f5635899c02493b13a1fff3341fd136e5f12c5b1e119e49630e2c8224e2e7',8892,NULL,'2026-08-08 19:57:57','0x4aca8cb9bdbdf2f840f5d864f77addca19ecd0411f9aee8fd9bc47c5a19699de');
/*!40000 ALTER TABLE `chain_anchors` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `settlement_outbox`
--

DROP TABLE IF EXISTS `settlement_outbox`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `settlement_outbox` (
  `msg_id` bigint NOT NULL AUTO_INCREMENT,
  `msg_type` varchar(40) COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'ANCHOR_FINALIZED',
  `operation_id` varchar(66) COLLATE utf8mb4_unicode_ci NOT NULL,
  `business_domain` varchar(32) COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '',
  `subject_id` varchar(128) COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '',
  `evidence_batch_id` varchar(64) COLLATE utf8mb4_unicode_ci NOT NULL,
  `evidence_root` varchar(64) COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '',
  `tx_hash` varchar(128) COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '',
  `block_number` bigint unsigned NOT NULL DEFAULT '0',
  `contract_address` varchar(64) COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '',
  `chain_id` bigint NOT NULL DEFAULT '0',
  `status` varchar(32) COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'PENDING',
  `worker_id` varchar(128) COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '',
  `attempt` int NOT NULL DEFAULT '0',
  `last_error` text COLLATE utf8mb4_unicode_ci,
  `processed_at` datetime DEFAULT NULL,
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`msg_id`),
  UNIQUE KEY `uq_settle_outbox` (`operation_id`,`evidence_batch_id`),
  KEY `idx_settle_outbox_status` (`status`,`updated_at`),
  KEY `idx_settle_outbox_worker` (`worker_id`,`updated_at`)
) ENGINE=InnoDB AUTO_INCREMENT=6 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `settlement_outbox`
--

LOCK TABLES `settlement_outbox` WRITE;
/*!40000 ALTER TABLE `settlement_outbox` DISABLE KEYS */;
INSERT INTO `settlement_outbox` VALUES (1,'ANCHOR_FINALIZED','1b35390af0219ab973f900c0c6ffdce6a15510dac4163da2d4eb0757ccdd4794','','','BATCH-1786214164271560426-evidence-worker','e5366b876a9ac3f719256ebfc355f4c140f7a3e6ea2cab09cdffb7c2c912baa4','0x0942c0e4f220a587846f62d4908b4cd9340e21bdba2535efed21b5a39ec920b3',12046,'0x23c294a664e79e9024a5a89d7282757225d4d221',20261209,'BLOCKED','settlement-feedback-worker',1,'settlement: anchor not fully anchored (EVIDENCE_ROOT_MISMATCH): not anchored: on_chain_root != local_root (tx_hash alone is never anchoring, SOP §8.5) — BLOCKED (D2 hard rule)','2026-08-08 18:40:50','2026-08-08 18:40:50','2026-08-08 18:40:50'),(2,'ANCHOR_FINALIZED','2b2fe6060dcbb9cc3fc1c622e80abb3c09871f600d655c90f40d77cfefdcd756','','','BATCH-1786214164271560426-evidence-worker','e5366b876a9ac3f719256ebfc355f4c140f7a3e6ea2cab09cdffb7c2c912baa4','0x0942c0e4f220a587846f62d4908b4cd9340e21bdba2535efed21b5a39ec920b3',12046,'0x23c294a664e79e9024a5a89d7282757225d4d221',20261209,'BLOCKED','settlement-feedback-worker',1,'settlement: anchor not fully anchored (EVIDENCE_ROOT_MISMATCH): not anchored: on_chain_root != local_root (tx_hash alone is never anchoring, SOP §8.5) — BLOCKED (D2 hard rule)','2026-08-08 18:40:50','2026-08-08 18:40:50','2026-08-08 18:40:50'),(3,'ANCHOR_FINALIZED','89acaaa3cf839fe71f0c5f00ded5ac8eceec48c1fd2737fbbf788df0fc697381','','','BATCH-1786214164271560426-evidence-worker','e5366b876a9ac3f719256ebfc355f4c140f7a3e6ea2cab09cdffb7c2c912baa4','0x0942c0e4f220a587846f62d4908b4cd9340e21bdba2535efed21b5a39ec920b3',12046,'0x23c294a664e79e9024a5a89d7282757225d4d221',20261209,'BLOCKED','settlement-feedback-worker',1,'settlement: anchor not fully anchored (EVIDENCE_ROOT_MISMATCH): not anchored: on_chain_root != local_root (tx_hash alone is never anchoring, SOP §8.5) — BLOCKED (D2 hard rule)','2026-08-08 18:40:50','2026-08-08 18:40:50','2026-08-08 18:40:50'),(4,'ANCHOR_FINALIZED','ed152b6f403b7d4e83f03bf52402a969589b856c73dac05d98d942481b04a77f','','','BATCH-1786219074962749303-evidence-worker','86b3032929e4f7519f55959ddf64af37425ce6fd9604e22e7812b711f679c78d','0xc61f5635899c02493b13a1fff3341fd136e5f12c5b1e119e49630e2c8224e2e7',8892,'0x23c294a664e79e9024a5a89d7282757225d4d221',20261209,'SETTLED','settlement-feedback-worker',2,NULL,'2026-08-08 20:07:22','2026-08-08 19:57:58','2026-08-08 20:07:22');
/*!40000 ALTER TABLE `settlement_outbox` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `settlement_record`
--

DROP TABLE IF EXISTS `settlement_record`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `settlement_record` (
  `settlement_id` varchar(64) NOT NULL,
  `settlement_type` varchar(24) NOT NULL,
  `operation_id` varchar(64) NOT NULL,
  `evidence_root` varchar(64) NOT NULL DEFAULT '',
  `evidence_set_id` varchar(64) NOT NULL DEFAULT '',
  `anchor_id` varchar(64) NOT NULL DEFAULT '',
  `state` varchar(40) NOT NULL,
  `result` varchar(40) NOT NULL DEFAULT '',
  `policy_version` int unsigned NOT NULL DEFAULT '1',
  `anchor_block_number` bigint unsigned NOT NULL DEFAULT '0',
  `submitter_id` varchar(64) NOT NULL DEFAULT '',
  `conflict_ref` varchar(64) NOT NULL DEFAULT '',
  `created_at` bigint NOT NULL,
  `finalized_at` bigint NOT NULL DEFAULT '0',
  `chain_tx_hash` varchar(128) NOT NULL DEFAULT '',
  `subject_id` varchar(128) NOT NULL DEFAULT '',
  `decision` varchar(40) NOT NULL DEFAULT '',
  `reason_code` varchar(128) NOT NULL DEFAULT '',
  `previous_state_digest` varchar(64) NOT NULL DEFAULT '',
  `resulting_transition_type` varchar(48) NOT NULL DEFAULT '',
  `authority_version` int unsigned NOT NULL DEFAULT '1',
  PRIMARY KEY (`settlement_id`),
  KEY `idx_settl_operation` (`operation_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `settlement_record`
--

LOCK TABLES `settlement_record` WRITE;
/*!40000 ALTER TABLE `settlement_record` DISABLE KEYS */;
INSERT INTO `settlement_record` VALUES ('1cab5325d01a09f3ed93af3df7e561b1a9255567f60fd7f13c88ac333dd2e388','UPGRADE','ed152b6f403b7d4e83f03bf52402a969589b856c73dac05d98d942481b04a77f','86b3032929e4f7519f55959ddf64af37425ce6fd9604e22e7812b711f679c78d','BATCH-1786219074962749303-evidence-worker','BATCH-1786219074962749303-evidence-worker','SETTLED_UNTRUSTED','SETTLED_UNTRUSTED',1,8892,'settlement-service@v1','',0,1786219642,'0xc61f5635899c02493b13a1fff3341fd136e5f12c5b1e119e49630e2c8224e2e7','VEHICLE_P0_002','SETTLED_UNTRUSTED','EVIDENCE_ADVERSE_OR_CONFLICT (fail-closed)','86b3032929e4f7519f55959ddf64af37425ce6fd9604e22e7812b711f679c78d','NONE',1);
/*!40000 ALTER TABLE `settlement_record` ENABLE KEYS */;
UNLOCK TABLES;
/*!50003 SET @saved_cs_client      = @@character_set_client */ ;
/*!50003 SET @saved_cs_results     = @@character_set_results */ ;
/*!50003 SET @saved_col_connection = @@collation_connection */ ;
/*!50003 SET character_set_client  = utf8mb4 */ ;
/*!50003 SET character_set_results = utf8mb4 */ ;
/*!50003 SET collation_connection  = utf8mb4_0900_ai_ci */ ;
/*!50003 SET @saved_sql_mode       = @@sql_mode */ ;
/*!50003 SET sql_mode              = 'ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION' */ ;
DELIMITER ;;
/*!50003 CREATE*/ /*!50017 DEFINER=`aegisdrive_app`@`%`*/ /*!50003 TRIGGER `trg_settlement_require_anchor_insert` BEFORE INSERT ON `settlement_record` FOR EACH ROW BEGIN
	-- D2 anchor hard rule: a SETTLED_* row is only lawful when the evidence set
	-- it settles was genuinely anchored on the real chain (evidence_batch ->
	-- status='ANCHORED' AND real tx_hash AND block_number>0). Without a real
	-- anchor receipt the SETTLED state is refused (fail-closed; no synthetic anchor).
	IF NEW.state LIKE 'SETTLED%' THEN
		IF NOT EXISTS (
			SELECT 1 FROM evidence_batches eb
			WHERE eb.batch_id IN (NEW.anchor_id, NEW.evidence_set_id, NEW.operation_id)
			  AND eb.status = 'ANCHORED'
			  AND eb.tx_hash IS NOT NULL AND eb.tx_hash <> ''
			  AND eb.block_number IS NOT NULL AND eb.block_number > 0
		) THEN
			SIGNAL SQLSTATE '45000'
			SET MESSAGE_TEXT = 'settlement SETTLED requires a genuinely ANCHORED evidence batch (D2 anchor hard rule; ref denied)';
		END IF;
	END IF;
END */;;
DELIMITER ;
/*!50003 SET sql_mode              = @saved_sql_mode */ ;
/*!50003 SET character_set_client  = @saved_cs_client */ ;
/*!50003 SET character_set_results = @saved_cs_results */ ;
/*!50003 SET collation_connection  = @saved_col_connection */ ;
/*!50003 SET @saved_cs_client      = @@character_set_client */ ;
/*!50003 SET @saved_cs_results     = @@character_set_results */ ;
/*!50003 SET @saved_col_connection = @@collation_connection */ ;
/*!50003 SET character_set_client  = utf8mb4 */ ;
/*!50003 SET character_set_results = utf8mb4 */ ;
/*!50003 SET collation_connection  = utf8mb4_0900_ai_ci */ ;
/*!50003 SET @saved_sql_mode       = @@sql_mode */ ;
/*!50003 SET sql_mode              = 'ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION' */ ;
DELIMITER ;;
/*!50003 CREATE*/ /*!50017 DEFINER=`aegisdrive_app`@`%`*/ /*!50003 TRIGGER `trg_settlement_require_anchor_update` BEFORE UPDATE ON `settlement_record` FOR EACH ROW BEGIN
	-- D2 anchor hard rule: a SETTLED_* row is only lawful when the evidence set
	-- it settles was genuinely anchored on the real chain (evidence_batch ->
	-- status='ANCHORED' AND real tx_hash AND block_number>0). Without a real
	-- anchor receipt the SETTLED state is refused (fail-closed; no synthetic anchor).
	IF NEW.state LIKE 'SETTLED%' THEN
		IF NOT EXISTS (
			SELECT 1 FROM evidence_batches eb
			WHERE eb.batch_id IN (NEW.anchor_id, NEW.evidence_set_id, NEW.operation_id)
			  AND eb.status = 'ANCHORED'
			  AND eb.tx_hash IS NOT NULL AND eb.tx_hash <> ''
			  AND eb.block_number IS NOT NULL AND eb.block_number > 0
		) THEN
			SIGNAL SQLSTATE '45000'
			SET MESSAGE_TEXT = 'settlement SETTLED requires a genuinely ANCHORED evidence batch (D2 anchor hard rule; ref denied)';
		END IF;
	END IF;
END */;;
DELIMITER ;
/*!50003 SET sql_mode              = @saved_sql_mode */ ;
/*!50003 SET character_set_client  = @saved_cs_client */ ;
/*!50003 SET character_set_results = @saved_cs_results */ ;
/*!50003 SET collation_connection  = @saved_col_connection */ ;

--
-- Table structure for table `settlement_provenance_verification`
--

DROP TABLE IF EXISTS `settlement_provenance_verification`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `settlement_provenance_verification` (
  `verification_id` varchar(64) NOT NULL,
  `settlement_id` varchar(64) NOT NULL,
  `anchor_id` varchar(64) NOT NULL DEFAULT '',
  `operation_id` varchar(64) NOT NULL DEFAULT '',
  `source_platform` varchar(64) NOT NULL DEFAULT '',
  `settlement_platform` varchar(64) NOT NULL DEFAULT '',
  `settlement_role_id` varchar(64) NOT NULL DEFAULT '',
  `tx_hash` varchar(128) NOT NULL DEFAULT '',
  `block_number` bigint unsigned NOT NULL DEFAULT '0',
  `on_chain_root` varchar(64) NOT NULL DEFAULT '',
  `local_root` varchar(64) NOT NULL DEFAULT '',
  `root_match` tinyint(1) NOT NULL DEFAULT '0',
  `platform_independent` tinyint(1) NOT NULL DEFAULT '0',
  `tx_found_on_chain` tinyint(1) NOT NULL DEFAULT '0',
  `finalized` tinyint(1) NOT NULL DEFAULT '0',
  `verified` tinyint(1) NOT NULL DEFAULT '0',
  `denied_reason` varchar(255) NOT NULL DEFAULT '',
  `verdict_at` bigint NOT NULL DEFAULT '0',
  `policy_version` int unsigned NOT NULL DEFAULT '1',
  `content_hash` varchar(64) NOT NULL DEFAULT '',
  `status` varchar(24) NOT NULL DEFAULT 'ACTIVE',
  `created_at` bigint NOT NULL,
  `effective_block` bigint unsigned NOT NULL DEFAULT '0',
  `chain_tx_hash` varchar(128) NOT NULL DEFAULT '',
  PRIMARY KEY (`verification_id`),
  KEY `idx_spv_settlement` (`settlement_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `settlement_provenance_verification`
--

LOCK TABLES `settlement_provenance_verification` WRITE;
/*!40000 ALTER TABLE `settlement_provenance_verification` DISABLE KEYS */;
INSERT INTO `settlement_provenance_verification` VALUES ('a1ba14d05625582af9e1a12eb8f03c4e6655ecdb71c1c12810da444c1f79c765','59d530f6903e48b7e98326c159034d6fbebd5ac77cdc078481358c484b85df96','1b35390af0219ab973f900c0c6ffdce6a15510dac4163da2d4eb0757ccdd4794','1b35390af0219ab973f900c0c6ffdce6a15510dac4163da2d4eb0757ccdd4794','chain-anchor-plane','evidence-settlement-plane','ota-settlement-role','95a53f2b1a06cdfc5761a89059524d6dc55b024a13e6450df427df8a83f29d24',500,'bae4af442cc2f4f1977cfeef71f35bea1286db272b16c41b803b239158ddcf95','bae4af442cc2f4f1977cfeef71f35bea1286db272b16c41b803b239158ddcf95',0,1,1,1,0,'OTA_FLASH_RECEIPT_MISMATCH (fail-closed)',1900000500,7,'','ACTIVE',1900000500,500,'95a53f2b1a06cdfc5761a89059524d6dc55b024a13e6450df427df8a83f29d24'),('b09094c2ab5977533c189ec29642a0919daa5d290fe82f5473c8e15618deda6a','d978856a3300f2c5d3a31930c6ffe01e5c45b8ab40c292ffa931cdb348a70671','89acaaa3cf839fe71f0c5f00ded5ac8eceec48c1fd2737fbbf788df0fc697381','89acaaa3cf839fe71f0c5f00ded5ac8eceec48c1fd2737fbbf788df0fc697381','chain-anchor-plane','evidence-settlement-plane','ota-settlement-role','9dac3120b5fce659f677dd78d1a2f8a7f3ad178839548331ea2d073cffc8ae85',500,'2dd75f50be230469e6944b30e8d2037addba4cbd489819bbca967226fb1307da','2dd75f50be230469e6944b30e8d2037addba4cbd489819bbca967226fb1307da',1,1,1,1,1,'',1900000500,7,'','ACTIVE',1900000500,500,'9dac3120b5fce659f677dd78d1a2f8a7f3ad178839548331ea2d073cffc8ae85'),('d0bec1ff2c25398090f7c8a27dbc402489f7b0a97a4a1b186d5249484ef72c9c','1cab5325d01a09f3ed93af3df7e561b1a9255567f60fd7f13c88ac333dd2e388','BATCH-1786219074962749303-evidence-worker','ed152b6f403b7d4e83f03bf52402a969589b856c73dac05d98d942481b04a77f','chain-anchor-plane','evidence-settlement-plane','settlement-service@v1','0xc61f5635899c02493b13a1fff3341fd136e5f12c5b1e119e49630e2c8224e2e7',8892,'86b3032929e4f7519f55959ddf64af37425ce6fd9604e22e7812b711f679c78d','86b3032929e4f7519f55959ddf64af37425ce6fd9604e22e7812b711f679c78d',1,1,1,1,1,'EVIDENCE_ADVERSE_OR_CONFLICT (fail-closed)',1786219642,1,'','ACTIVE',1786219078,8892,'0xc61f5635899c02493b13a1fff3341fd136e5f12c5b1e119e49630e2c8224e2e7'),('f3e1b1e991bc683ca3cd2e859a0ca361a46c54e135b9beaa06cf4c07e4c53c52','ca640dce891313b831735de9c6ee9273188fd890fdf951761301634e9fd663e7','2b2fe6060dcbb9cc3fc1c622e80abb3c09871f600d655c90f40d77cfefdcd756','2b2fe6060dcbb9cc3fc1c622e80abb3c09871f600d655c90f40d77cfefdcd756','chain-anchor-plane','evidence-settlement-plane','ota-settlement-role','8c40cd1c70eae540cfac460f269b4efc260a0126ec466de7e9a721af5aca133c',500,'251a5ff603d852f78ea023f88ca19a5ac79aed103b4b95d3e3dee87a1188c74b','251a5ff603d852f78ea023f88ca19a5ac79aed103b4b95d3e3dee87a1188c74b',0,1,1,1,0,'§20.3 check 3/7: gateway binding replaced (permit 0xec95203b19aaac5d0dc695411a3c3e9a29f9dc4fe1ad975e73ffae0b701a7e1c, current 0xb40b28650e1760c9f14f68eda718f976bc690bf334215ecd8f892aa53090c747)',1900000500,7,'','ACTIVE',1900000500,500,'8c40cd1c70eae540cfac460f269b4efc260a0126ec466de7e9a721af5aca133c');
/*!40000 ALTER TABLE `settlement_provenance_verification` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `state_transition_requirement`
--

DROP TABLE IF EXISTS `state_transition_requirement`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `state_transition_requirement` (
  `requirement_id` varchar(64) NOT NULL,
  `source_settlement_id` varchar(64) NOT NULL DEFAULT '',
  `affected_domain_id` varchar(48) NOT NULL,
  `affected_object_id` varchar(64) NOT NULL,
  `requirement_type` varchar(48) NOT NULL,
  `severity` int unsigned NOT NULL DEFAULT '0',
  `required_authority` varchar(48) NOT NULL,
  `evidence_root` varchar(64) NOT NULL DEFAULT '',
  `deadline` bigint NOT NULL DEFAULT '0',
  `status` varchar(24) NOT NULL,
  `created_at` bigint NOT NULL,
  `policy_version` int unsigned NOT NULL DEFAULT '1',
  `chain_tx_hash` varchar(128) NOT NULL DEFAULT '',
  `operation_id` varchar(66) DEFAULT NULL,
  PRIMARY KEY (`requirement_id`),
  KEY `idx_str_settlement` (`source_settlement_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `state_transition_requirement`
--

LOCK TABLES `state_transition_requirement` WRITE;
/*!40000 ALTER TABLE `state_transition_requirement` DISABLE KEYS */;
INSERT INTO `state_transition_requirement` VALUES ('3269246755694da130ee607e0016ae18d2343b2e2d8e9fb8113c84ca137fc49d','ca640dce891313b831735de9c6ee9273188fd890fdf951761301634e9fd663e7','UPGRADE','2b2fe6060dcbb9cc3fc1c622e80abb3c09871f600d655c90f40d77cfefdcd756','SUSPEND_CAPABILITY',8,'GOVERNANCE_APPROVAL','251a5ff603d852f78ea023f88ca19a5ac79aed103b4b95d3e3dee87a1188c74b',0,'SATISFIED',1786212659,7,'','2b2fe6060dcbb9cc3fc1c622e80abb3c09871f600d655c90f40d77cfefdcd756'),('692a1f4e75a5afb7819b25f1088c602f258ce2cc53f6c210b4bd31d970540fdd','59d530f6903e48b7e98326c159034d6fbebd5ac77cdc078481358c484b85df96','UPGRADE','1b35390af0219ab973f900c0c6ffdce6a15510dac4163da2d4eb0757ccdd4794','SUSPEND_CAPABILITY',8,'GOVERNANCE_APPROVAL','bae4af442cc2f4f1977cfeef71f35bea1286db272b16c41b803b239158ddcf95',0,'SATISFIED',1786212659,7,'','1b35390af0219ab973f900c0c6ffdce6a15510dac4163da2d4eb0757ccdd4794'),('d7f32d1145868303f52901ef6b2a0073ed0fff7273966e0f5927cf9fed44cd6e','1cab5325d01a09f3ed93af3df7e561b1a9255567f60fd7f13c88ac333dd2e388','UPGRADE','ed152b6f403b7d4e83f03bf52402a969589b856c73dac05d98d942481b04a77f','SUSPEND_CAPABILITY',8,'GOVERNANCE_APPROVAL','86b3032929e4f7519f55959ddf64af37425ce6fd9604e22e7812b711f679c78d',0,'SATISFIED',1786219642,1,'','ed152b6f403b7d4e83f03bf52402a969589b856c73dac05d98d942481b04a77f');
/*!40000 ALTER TABLE `state_transition_requirement` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `domain_capability_epochs`
--

DROP TABLE IF EXISTS `domain_capability_epochs`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `domain_capability_epochs` (
  `capability_epoch_id` varchar(64) NOT NULL,
  `domain_id` varchar(32) NOT NULL,
  `subject_id` varchar(64) NOT NULL,
  `binding_id` varchar(64) NOT NULL,
  `binding_epoch` bigint NOT NULL,
  `domain_epoch` bigint NOT NULL,
  `capability_type` varchar(64) NOT NULL,
  `organization_scope_root` varchar(64) NOT NULL,
  `vehicle_scope_root` varchar(64) NOT NULL,
  `ecu_scope_root` varchar(64) NOT NULL,
  `object_scope_root` varchar(64) NOT NULL,
  `action_scope_bitmap` bigint unsigned NOT NULL DEFAULT '0',
  `maximum_operations` int unsigned NOT NULL DEFAULT '0',
  `minimum_trust_tier` smallint unsigned NOT NULL DEFAULT '0',
  `minimum_legitimacy_state` varchar(32) NOT NULL,
  `governance_projection_root` varchar(64) NOT NULL,
  `qualification_root` varchar(64) NOT NULL,
  `restriction_root` varchar(64) NOT NULL,
  `policy_epoch` bigint NOT NULL,
  `valid_from` bigint NOT NULL,
  `valid_until` bigint NOT NULL,
  `status` varchar(32) NOT NULL DEFAULT 'PROPOSED',
  `chain_tx_hash` varchar(128) NOT NULL,
  PRIMARY KEY (`capability_epoch_id`),
  KEY `idx_dce_status` (`status`),
  KEY `idx_dce_binding` (`binding_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `domain_capability_epochs`
--

LOCK TABLES `domain_capability_epochs` WRITE;
/*!40000 ALTER TABLE `domain_capability_epochs` DISABLE KEYS */;
INSERT INTO `domain_capability_epochs` VALUES ('0d44b71178fea9bddc12d908e4e8a0fd4f32c83ee2b8cdf472c0b43dc6907e40','ota','ef0de270f69d2ad0c25ad90043eedcb5d44f98161e5de0441adad40e61e7c5d4','ef0de270f69d2ad0c25ad90043eedcb5d44f98161e5de0441adad40e61e7c5d4',0,0,'OTA_INSTALL','','','','',0,0,0,'CLEAN','','','',1,1786219078,1817755078,'SUSPENDED','0x0000000000000000000000000000000000000000000000000000000000000000');
/*!40000 ALTER TABLE `domain_capability_epochs` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `operations`
--

DROP TABLE IF EXISTS `operations`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `operations` (
  `operation_id` varchar(66) NOT NULL,
  `business_type` varchar(32) NOT NULL,
  `subject_id` varchar(128) NOT NULL,
  `status` varchar(24) NOT NULL,
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `terminal_at` datetime DEFAULT NULL,
  PRIMARY KEY (`operation_id`),
  KEY `idx_ops_business` (`business_type`),
  KEY `idx_ops_status` (`status`),
  KEY `idx_ops_subject` (`subject_id`),
  CONSTRAINT `chk_operations_status` CHECK ((`status` in (_utf8mb4'REQUESTED',_utf8mb4'AUTHORIZED',_utf8mb4'EXECUTING',_utf8mb4'EXECUTED',_utf8mb4'EVIDENCED',_utf8mb4'ANCHORED',_utf8mb4'SETTLED',_utf8mb4'TRANSITIONED',_utf8mb4'COMPLETED')))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `operations`
--

LOCK TABLES `operations` WRITE;
/*!40000 ALTER TABLE `operations` DISABLE KEYS */;
INSERT INTO `operations` VALUES ('1b35390af0219ab973f900c0c6ffdce6a15510dac4163da2d4eb0757ccdd4794','OTA','304d3ed506d45d9e152cd9a7880f7e4afd737efd72ee0e9c394317c3f0ca79b0','COMPLETED','2026-08-08 18:10:59','2026-08-08 18:10:59'),('2b2fe6060dcbb9cc3fc1c622e80abb3c09871f600d655c90f40d77cfefdcd756','OTA','304d3ed506d45d9e152cd9a7880f7e4afd737efd72ee0e9c394317c3f0ca79b0','COMPLETED','2026-08-08 18:10:59','2026-08-08 18:10:59'),('89acaaa3cf839fe71f0c5f00ded5ac8eceec48c1fd2737fbbf788df0fc697381','OTA','304d3ed506d45d9e152cd9a7880f7e4afd737efd72ee0e9c394317c3f0ca79b0','COMPLETED','2026-08-08 18:10:58','2026-08-08 18:10:59'),('ed152b6f403b7d4e83f03bf52402a969589b856c73dac05d98d942481b04a77f','OTA','VEHICLE_P0_002','COMPLETED','2026-08-08 19:57:54','2026-08-08 20:07:22');
/*!40000 ALTER TABLE `operations` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `anchor_requests`
--

DROP TABLE IF EXISTS `anchor_requests`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `anchor_requests` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `anchor_request_id` varchar(128) NOT NULL,
  `batch_id` varchar(128) NOT NULL,
  `merkle_root` varchar(128) NOT NULL,
  `tx_hash` varchar(128) DEFAULT NULL,
  `status` varchar(32) NOT NULL DEFAULT 'SUBMITTING',
  `attempt` int NOT NULL DEFAULT '0',
  `worker_id` varchar(128) DEFAULT NULL,
  `submitted_at` datetime DEFAULT NULL,
  `tx_persisted_at` datetime DEFAULT NULL,
  `receipt_checked_at` datetime DEFAULT NULL,
  `last_error` text,
  `created_at` datetime DEFAULT CURRENT_TIMESTAMP,
  `updated_at` datetime DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `anchor_request_id` (`anchor_request_id`),
  KEY `idx_anchor_req_status` (`status`,`updated_at`),
  KEY `idx_anchor_req_batch` (`batch_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `anchor_requests`
--

LOCK TABLES `anchor_requests` WRITE;
/*!40000 ALTER TABLE `anchor_requests` DISABLE KEYS */;
/*!40000 ALTER TABLE `anchor_requests` ENABLE KEYS */;
UNLOCK TABLES;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2026-08-08 20:32:30
