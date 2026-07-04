# AegisDrive 测试矩阵

实际结果采用本次可运行命令和源码证据分层表述。未运行或未找到日志的用例写为“待补验证”，不计为 PASS。

|domain|测试编号|测试目标|输入/攻击方式|预期结果|实际结果|证据来源|结论|
|---|---|---|---|---|---|---|---|
|Ingress|ING-01|合法消息|签名 envelope + TELEMETRY_BATCH|进入业务 stream|Go 测试通过，TestValidEnvelopeIsPublished 覆盖|reports/reconstruct_scan/test_vehicle_ingress_go.txt|通过|
|Ingress|ING-02|payload_hash 不一致|篡改 payload_hash|拒绝并写 rejected stream|Go 测试通过，TestPayloadHashMismatchIsRejected 覆盖|reports/reconstruct_scan/test_vehicle_ingress_go.txt|通过|
|Ingress|ING-03|HMAC 错误|签名与密钥不匹配|INVALID_SIGNATURE|server.go 存在 VerifyHMAC；未见独立命名用例|apps/vehicle-ingress-go/internal/ingress/server.go|代码级存在，待补验证|
|Ingress|ING-04|timestamp 过期|超出 timestamp skew|REPLAY_DETECTED|server.go 存在 timestampAllowed；未见独立命名用例|apps/vehicle-ingress-go/internal/ingress/server.go|代码级存在，待补验证|
|Ingress|ING-05|nonce 重放|重复 nonce|REPLAY_DETECTED|Go 测试通过，TestNonceReplayIsRejected 覆盖|reports/reconstruct_scan/test_vehicle_ingress_go.txt|通过|
|Ingress|ING-06|seq 回退|后续 seq 小于已接受值|SEQ_ROLLBACK|Go 测试通过，TestSeqRollbackIsRejected 覆盖|reports/reconstruct_scan/test_vehicle_ingress_go.txt|通过|
|Ingress|ING-07|gateway binding 错误|vehicle_id 与 gateway 绑定不一致|FORBIDDEN|server.go 检查 record.VehicleID；需补命名用例|apps/vehicle-ingress-go/internal/ingress/server.go|代码级存在，待补验证|
|Ingress|ING-08|scope 越权|event_type 超出 auth_scopes|SCOPE_MISMATCH|Go 测试通过，TestScopeMismatchIsRejected 覆盖|reports/reconstruct_scan/test_vehicle_ingress_go.txt|通过|
|Ingress|ING-09|rate limit 超限|一分钟内超过配置阈值|RATE_LIMITED|Go 测试通过，TestRateLimitIsRejected 覆盖|reports/reconstruct_scan/test_vehicle_ingress_go.txt|通过|
|Ingress|ING-10|rejected stream 写入|任一拒绝路径|vehicle.ingress.rejected 有记录|payload_hash 用例验证 rejected stream 长度|reports/reconstruct_scan/test_vehicle_ingress_go.txt|通过|
|OTA|OTA-01|manifest 正常获取|GET release manifest|返回 manifest|Cloud API handler 存在，未运行端到端服务|apps/cloud-api-go/internal/http/handlers/ota.go|代码级存在，待补验证|
|OTA|OTA-02|chunk hash 校验|chunk hash 与 manifest 不一致|拒绝安装|Gateway 源码检查 chunk_hash_mismatch 路径；未运行 C++ 集成测试|apps/gateway-cpp/src/gateway_ota_runtime.cpp|代码级存在，待补验证|
|OTA|OTA-03|密钥授权失败|无 scoped authorization|key-grant 拒绝|keygrantsvc 测试随 cloud-api go test 通过|reports/reconstruct_scan/test_cloud_api_go.txt|通过|
|OTA|OTA-04|解密失败|AES-GCM tag 或 key 错误|aes_gcm_decrypt_failed|ota_decryptor 源码存在；未运行端到端失败日志|apps/gateway-cpp/src/ota_decryptor.cpp|代码级存在，待补验证|
|OTA|OTA-05|明文 hash 不一致|expected_plaintext_hash 不匹配|阻断安装|Gateway 源码存在 plaintext hash mismatch 路径|apps/gateway-cpp/src/gateway_ota_runtime.cpp|代码级存在，待补验证|
|OTA|OTA-06|行驶中安装阻断|车辆速度非安全状态|安装前置条件失败|policy guard 与守护测试存在；未运行实车/仿真日志|tests/test_p0_runtime_closed.py|部分完成|
|OTA|OTA-07|低电量安装阻断|battery 低于阈值|安装前置条件失败|源码检索有策略路径；未见独立运行日志|apps/gateway-cpp/src/gateway_ota_runtime.cpp|代码级存在，待补验证|
|OTA|OTA-08|inactive slot 写入|下载并校验后写非活动槽|slot 状态更新|Gateway 源码存在 slots 目录与 inactive slot 路径|apps/gateway-cpp/src/gateway_ota_runtime.cpp|代码级存在，待补验证|
|OTA|OTA-09|安装结果 evidence|OTA_INSTALL_RESULT envelope|Ingress 投递，worker 持久化|cloud-workers OTA go test 通过；C++ 到 Ingress 端到端待补|reports/reconstruct_scan/test_cloud_workers_go.txt|部分完成|
|Digital Key|DK-01|有效授权允许|profile 有 active grant|ALLOW|digital_key_policy.cpp 有 ALLOW 路径，pytest 守护通过|reports/reconstruct_scan/test_root_pytest.txt|通过|
|Digital Key|DK-02|过期拒绝|valid_until < now|AUTH_EXPIRED|pytest 守护与源码检查覆盖|reports/reconstruct_scan/test_root_pytest.txt|通过|
|Digital Key|DK-03|revoked 拒绝|revoked=true|AUTH_REVOKED|pytest 守护与源码检查覆盖|reports/reconstruct_scan/test_root_pytest.txt|通过|
|Digital Key|DK-04|subject mismatch 拒绝|subject_id 不一致|SUBJECT_MISMATCH|policy 源码存在；需补端到端日志|apps/gateway-cpp/src/digital_key_policy.cpp|代码级存在，待补验证|
|Digital Key|DK-05|vehicle mismatch 拒绝|vehicle_id 不一致|VEHICLE_MISMATCH|pytest 守护检查源码常量|reports/reconstruct_scan/test_root_pytest.txt|通过|
|Digital Key|DK-06|gateway mismatch 拒绝|gateway_id 不一致|GATEWAY_MISMATCH|pytest 守护检查源码常量|reports/reconstruct_scan/test_root_pytest.txt|通过|
|Digital Key|DK-07|scope mismatch 拒绝|action 不在 scopes|SCOPE_DENIED|pytest 守护检查源码常量|reports/reconstruct_scan/test_root_pytest.txt|通过|
|Digital Key|DK-08|客户端自报授权不可信|客户端填 ACTIVE/revoked=false|以 profile snapshot 为准|当前审计文档仍提示历史反模式；报告降格为待端到端核验|docs/audit/authorization_lifecycle_audit.md|部分完成|
|V2X|V2X-01|新鲜消息|timestamp 在窗口内|进入候选或确认|Go v2x tests 通过|reports/reconstruct_scan/test_cloud_workers_go.txt|通过|
|V2X|V2X-02|过期消息|超过 TTL/freshness|DENY/EXPIRED|Go/C++ 源码存在，未见端到端日志|apps/cloud-workers-go/internal/v2x/policy.go; apps/gateway-cpp/src/v2x_policy.cpp|代码级存在，待补验证|
|V2X|V2X-03|nonce 重放|重复 nonce|REPLAY_DETECTED|C++ 源码存在 seen_nonces；端到端待补|apps/gateway-cpp/src/v2x_policy.cpp|代码级存在，待补验证|
|V2X|V2X-04|sender revoked|sender_revoked=true|DENY|C++ 与 Go 策略均有 revoked gate|apps/gateway-cpp/src/v2x_policy.cpp; apps/cloud-workers-go/internal/v2x/policy.go|代码级存在，待补验证|
|V2X|V2X-05|sender untrusted|sender_trusted=false 或分数过低|DENY|C++/Go 策略存在；Go test 通过|reports/reconstruct_scan/test_cloud_workers_go.txt|通过|
|V2X|V2X-06|候选池未达阈值|support_count < threshold|CANDIDATE|CandidatePool tests 通过|reports/reconstruct_scan/test_cloud_workers_go.txt|通过|
|V2X|V2X-07|权重不足|total_weight < weight_threshold|CANDIDATE/DENY|Go 策略存在；真实多实例未测|reports/reconstruct_scan/test_cloud_workers_go.txt|部分完成|
|V2X|V2X-08|阈值确认|support_count 与 weight 均达标|CONFIRMED|Go tests 通过；真实多实例待补|reports/reconstruct_scan/test_cloud_workers_go.txt|部分完成|
|Evidence/Anchor|EA-01|正常事件入库|合法 evidence event|进入 evidence_events|evidence worker tests 通过|reports/reconstruct_scan/test_cloud_workers_go.txt|通过|
|Evidence/Anchor|EA-02|prev_event_hash 连续|连续 hash chain|通过|Gateway evidence_policy 源码存在；端到端待补|apps/gateway-cpp/src/evidence_policy.cpp|代码级存在，待补验证|
|Evidence/Anchor|EA-03|payload 篡改检测|event_hash/payload_hash 不一致|拒绝或标记失败|protocol/evidence tests 通过|reports/reconstruct_scan/test_cloud_workers_go.txt|通过|
|Evidence/Anchor|EA-04|batch root 生成|多事件批处理|生成 batch_root/merkle_root|cloud-workers protocol/evidence tests 通过|reports/reconstruct_scan/test_cloud_workers_go.txt|通过|
|Evidence/Anchor|EA-05|tx_hash 记录|链写返回 tx_hash|PENDING/ANCHORED 记录 tx_hash|anchor worker tests 通过；未跑 live Besu|reports/reconstruct_scan/test_cloud_workers_go.txt|部分完成|
|Evidence/Anchor|EA-06|receipt pending 不标 ANCHORED|tx 未出 receipt|PENDING_RECEIPT|anchor worker 源码与测试通过|reports/reconstruct_scan/test_cloud_workers_go.txt|通过|
|Evidence/Anchor|EA-07|receipt success 才标 ANCHORED|回执 success + block_number|ANCHORED|anchor worker 源码与测试通过|reports/reconstruct_scan/test_cloud_workers_go.txt|通过|
|Evidence/Anchor|EA-08|block_number 不伪造|无 block_number|不写成功区块|anchor worker 源码与 no_fake_success pytest 通过|reports/reconstruct_scan/test_root_pytest.txt|通过|
|Evidence/Anchor|EA-09|anchor failed 重试/失败|Besu 不可用或交易失败|RETRYABLE_FAILED/FAILED|anchor worker tests 通过；live Besu 待补|reports/reconstruct_scan/test_cloud_workers_go.txt|部分完成|
|Blockchain/Besu|BC-01|RPC 可达|调用 Besu JSON-RPC|返回响应|本次未启动 docker compose|infra/docker/docker-compose.yml|待补验证|
|Blockchain/Besu|BC-02|chain id 正确|读取 genesis/config|chainId=20261209|配置文件核验|infra/besu/genesis.json|代码级存在|
|Blockchain/Besu|BC-03|合约地址存在|部署后地址读取|返回地址|合约源码存在，部署日志未运行|contracts/contracts/*.sol|待补验证|
|Blockchain/Besu|BC-04|交易回执可查|eth_getTransactionReceipt|返回 receipt|未启动 Besu live test|reports/reconstruct_scan/test_contracts_npm.txt|待补验证|
|Blockchain/Besu|BC-05|开发链边界|检查默认 genesis|clique 开发链|默认 genesis 为 clique，QBFT 目录存在|infra/besu/genesis.json; infra/besu/qbft/genesis.json|通过|
|Console|FE-01|前端 typecheck|npm run typecheck|类型检查通过|vue-tsc 无错误|reports/reconstruct_scan/test_console_typecheck.txt|通过|
|Console|FE-02|前端 build|npm run build|生产构建通过|vite build 成功，存在大 chunk 警告|reports/reconstruct_scan/test_console_build.txt|通过|
|Gateway C++|CPP-01|C++ ctest|ctest --output-on-failure|注册测试运行|No tests were found|reports/reconstruct_scan/test_gateway_cpp_ctest.txt|无注册测试|