<template>
  <DashboardLayout>
    <template #left>
      <div class="ota-release__left">
        <div class="topbar">
          <button
            class="back-btn"
            @click="goBack"
          >
            <span class="back-btn__arrow">&#8249;</span>
            <span>返回监控中心</span>
          </button>
          <button
            class="refresh-btn"
            :disabled="refreshing"
            @click="onRefresh"
          >
            <span
              class="refresh-btn__icon"
              :class="{ 'is-spinning': refreshing }"
            >&#8635;</span>
            <span>{{ refreshing ? '刷新中' : '刷新' }}</span>
          </button>
        </div>

        <PanelCard
          title="固件概览"
          :extra="loading ? '加载中' : '实时'"
        >
          <div
            v-if="loading"
            class="skeleton-box"
          >
            <div class="skeleton skeleton--line" />
            <div class="skeleton skeleton--line" />
          </div>
          <div
            v-else
            class="summary-grid"
          >
            <div class="summary-item">
              <span class="summary-item__label">固件总数</span>
              <span class="summary-item__value">{{ releases.length }}</span>
            </div>
            <div class="summary-item">
              <span class="summary-item__label">已发布</span>
              <span class="summary-item__value summary-item__value--success">{{ publishedCount }}</span>
            </div>
            <div class="summary-item">
              <span class="summary-item__label">已锚定</span>
              <span class="summary-item__value summary-item__value--success">{{ anchoredCount }}</span>
            </div>
            <div class="summary-item">
              <span class="summary-item__label">已撤销</span>
              <span class="summary-item__value summary-item__value--warning">{{ revokedCount }}</span>
            </div>
            <div class="summary-item">
              <span class="summary-item__label">活动数</span>
              <span class="summary-item__value">{{ campaigns.length }}</span>
            </div>
            <div class="summary-item">
              <span class="summary-item__label">进行中</span>
              <span class="summary-item__value summary-item__value--success">{{ activeCampaignCount }}</span>
            </div>
          </div>
        </PanelCard>

        <PanelCard
          title="OTA 活动列表"
          :extra="`${campaigns.length} 个`"
        >
          <div
            v-if="loading"
            class="skeleton-box"
          >
            <div class="skeleton skeleton--line" />
            <div class="skeleton skeleton--line" />
          </div>
          <div
            v-else-if="campaigns.length"
            class="campaign-list"
          >
            <div
              v-for="camp in campaigns"
              :key="camp.campaign_id"
              class="campaign-list__item"
            >
              <div class="campaign-list__header">
                <span
                  class="campaign-list__id"
                  :title="camp.campaign_id"
                >{{ camp.campaign_id }}</span>
                <span
                  class="status-badge"
                  :style="campaignStatusStyle(camp.status)"
                >{{ camp.status }}</span>
              </div>
              <div class="campaign-list__meta">
                <span>{{ camp.name || '--' }}</span>
                <span>{{ camp.strategy }}</span>
              </div>
              <div class="campaign-list__actions">
                <button
                  v-if="camp.status === 'CREATED'"
                  class="mini-btn mini-btn--ok"
                  :disabled="actingId === camp.campaign_id"
                  @click="onCampaignAction(camp.campaign_id, 'start')"
                >
                  启动
                </button>
                <button
                  v-if="camp.status === 'STARTED'"
                  class="mini-btn mini-btn--warn"
                  :disabled="actingId === camp.campaign_id"
                  @click="onCampaignAction(camp.campaign_id, 'pause')"
                >
                  暂停
                </button>
                <button
                  v-if="camp.status !== 'REVOKED' && camp.status !== 'COMPLETED'"
                  class="mini-btn mini-btn--danger"
                  :disabled="actingId === camp.campaign_id"
                  @click="onCampaignAction(camp.campaign_id, 'revoke')"
                >
                  撤销
                </button>
              </div>
            </div>
          </div>
          <div
            v-else
            class="placeholder"
          >
            暂无 OTA 活动
          </div>
        </PanelCard>
      </div>
    </template>

    <template #center>
      <div class="ota-release__center">
        <div class="workflow-strip">
          <button
            v-for="step in workflowSteps"
            :key="step.key"
            type="button"
            class="workflow-step"
            :class="`is-${step.tone}`"
            @click="activeFilter = step.filter"
          >
            <AppIcon
              :name="step.icon"
              :size="15"
            />
            <span class="workflow-step__label">{{ step.label }}</span>
            <span class="workflow-step__value">{{ step.value }}</span>
          </button>
        </div>

        <PanelCard title="上传固件包">
          <div
            class="upload-zone"
            :class="{ 'is-dragover': dragOver, 'is-uploading': uploading }"
            @dragover.prevent="dragOver = true"
            @dragleave.prevent="dragOver = false"
            @drop.prevent="onFileDrop"
            @click="openFilePicker"
          >
            <input
              ref="fileInputRef"
              type="file"
              accept=".bin,.img,.zip,.tar,.tar.gz"
              class="upload-zone__input"
              @change="onFileChange"
            >
            <div
              v-if="!selectedFile"
              class="upload-zone__prompt"
            >
              <AppIcon
                name="upload"
                :size="28"
              />
              <span class="upload-zone__title">点击选择固件文件</span>
              <span class="upload-zone__hint">支持 .bin / .img / .zip / .tar / .tar.gz 格式</span>
            </div>
            <div
              v-else
              class="upload-zone__file"
            >
              <AppIcon
                name="file"
                :size="18"
              />
              <span class="upload-zone__filename">{{ selectedFile.name }}</span>
              <span class="upload-zone__filesize">{{ formatFileSize(selectedFile.size) }}</span>
              <button
                class="upload-zone__clear"
                @click.stop="clearFile"
              >
                ×
              </button>
            </div>
          </div>

          <!-- 固件元信息 -->
          <div
            v-if="selectedFile"
            class="upload-form"
          >
            <div class="upload-form__grid">
              <input
                v-model="uploadForm.release_id"
                class="form-input"
                placeholder="Release ID *"
              >
              <input
                v-model="uploadForm.version"
                class="form-input"
                placeholder="版本号 *（如 v2.4.1）"
              >
              <input
                v-model="uploadForm.publisher"
                class="form-input"
                placeholder="发布者 *"
              >
              <input
                v-model="uploadForm.target_model"
                class="form-input"
                placeholder="目标车型"
              >
              <input
                v-model="uploadForm.target_vehicle"
                class="form-input"
                placeholder="目标车辆"
              >
              <input
                v-model="uploadForm.min_upgrade_version"
                class="form-input"
                placeholder="最低升级版本"
              >
              <select
                v-model="uploadForm.encryption_mode"
                class="form-input"
              >
                <option value="">
                  加密模式（可选）
                </option>
                <option value="none">
                  无加密
                </option>
                <option value="aes-256-gcm">
                  AES-256-GCM
                </option>
                <option value="aes-256-cbc">
                  AES-256-CBC
                </option>
              </select>
            </div>
            <div class="upload-form__actions">
              <div
                v-if="uploadProgress > 0 && uploadProgress < 100"
                class="upload-progress"
              >
                <div class="upload-progress__bar">
                  <div
                    class="upload-progress__fill"
                    :style="{ width: `${uploadProgress}%` }"
                  />
                </div>
                <span class="upload-progress__text">{{ uploadProgress }}%</span>
              </div>
              <button
                class="action-btn action-btn--upload"
                :disabled="!canUpload || uploading"
                @click="handleUpload"
              >
                <AppIcon
                  v-if="!uploading"
                  name="cloud-upload"
                  :size="13"
                />
                {{ uploading ? '上传中...' : '上传固件' }}
              </button>
              <button
                class="action-btn action-btn--cancel"
                @click="clearFile"
              >
                取消
              </button>
            </div>
          </div>

          <!-- 上传结果 -->
          <div
            v-if="uploadResult"
            :class="['upload-result', `upload-result--${uploadResult.type}`]"
          >
            <AppIcon
              :name="uploadResult.type === 'success' ? 'circle-check' : 'circle-x'"
              :size="14"
            />
            <span>{{ uploadResult.message }}</span>
          </div>
        </PanelCard>

        <PanelCard
          title="固件发布列表"
          :extra="`${releases.length} 个`"
        >
          <div class="filter-row">
            <button
              v-for="tab in filterTabs"
              :key="tab.value"
              class="filter-tab"
              :class="{ 'is-active': activeFilter === tab.value }"
              @click="activeFilter = tab.value"
            >
              {{ tab.label }}
            </button>
          </div>

          <div
            v-if="loading"
            class="skeleton-box"
          >
            <div class="skeleton skeleton--line" />
            <div class="skeleton skeleton--line" />
            <div class="skeleton skeleton--line" />
            <div class="skeleton skeleton--line" />
          </div>
          <div
            v-else-if="filteredReleases.length"
            class="release-table"
          >
            <div class="release-table__head">
              <span class="release-table__col release-table__col--id">Release ID</span>
              <span class="release-table__col release-table__col--ver">版本</span>
              <span class="release-table__col release-table__col--model">车型</span>
              <span class="release-table__col release-table__col--size">大小</span>
              <span class="release-table__col release-table__col--status">状态</span>
              <span class="release-table__col release-table__col--actions">操作</span>
            </div>
            <div class="release-table__body">
              <div
                v-for="rel in filteredReleases"
                :key="rel.release_id"
                class="release-table__row"
                :class="{ 'is-selected': selectedReleaseId === rel.release_id }"
                @click="selectRelease(rel)"
              >
                <span
                  class="release-table__col release-table__col--id"
                  :title="rel.release_id"
                >{{ rel.release_id }}</span>
                <span class="release-table__col release-table__col--ver">{{ rel.version }}</span>
                <span class="release-table__col release-table__col--model">{{ rel.target_model }}</span>
                <span class="release-table__col release-table__col--size">{{ formatFileSize(rel.package_size) }}</span>
                <span class="release-table__col release-table__col--status">
                  <span
                    class="status-badge"
                    :style="releaseStatusStyle(rel.status)"
                  >{{ releaseStatusLabel(rel.status) }}</span>
                </span>
                <span class="release-table__col release-table__col--actions">
                  <button
                    v-if="rel.status === 'UPLOADED'"
                    class="mini-btn mini-btn--ok"
                    :disabled="actingId === rel.release_id"
                    @click.stop="onReleaseAction(rel.release_id, 'publish')"
                  >发布</button>
                  <button
                    v-if="rel.status === 'PUBLISHED'"
                    class="mini-btn mini-btn--anchor"
                    :disabled="actingId === rel.release_id"
                    @click.stop="onReleaseAction(rel.release_id, 'anchor')"
                  >锚定</button>
                  <button
                    v-if="rel.status !== 'REVOKED'"
                    class="mini-btn mini-btn--warn"
                    :disabled="actingId === rel.release_id"
                    @click.stop="onReleaseAction(rel.release_id, 'revoke')"
                  >撤销</button>
                  <button
                    class="mini-btn mini-btn--danger"
                    :disabled="actingId === rel.release_id"
                    @click.stop="onReleaseAction(rel.release_id, 'delete')"
                  >删除</button>
                </span>
              </div>
            </div>
          </div>
          <div
            v-else
            class="placeholder"
          >
            暂无固件发布
          </div>
        </PanelCard>
      </div>
    </template>

    <template #right>
      <div class="ota-release__right">
        <PanelCard
          title="当前固件工作区"
          :extra="selectedRelease ? releaseStatusLabel(selectedRelease.status) : '未选择'"
        >
          <div
            v-if="selectedRelease"
            class="release-focus"
          >
            <div
              class="release-focus__id"
              :title="selectedRelease.release_id"
            >
              {{ selectedRelease.release_id }}
            </div>
            <div class="release-focus__meta">
              <span>版本 {{ selectedRelease.version || '--' }}</span>
              <span>{{ formatFileSize(selectedRelease.package_size) }}</span>
            </div>
            <div
              class="release-focus__hash"
              :title="selectedRelease.merkle_root || selectedRelease.manifest_hash"
            >
              {{ selectedRelease.merkle_root || selectedRelease.manifest_hash || '--' }}
            </div>
            <div class="release-focus__actions">
              <button
                v-if="selectedRelease.status === 'UPLOADED'"
                class="action-btn action-btn--submit"
                :disabled="actingId === selectedRelease.release_id"
                @click="onReleaseAction(selectedRelease.release_id, 'publish')"
              >
                发布
              </button>
              <button
                v-if="selectedRelease.status === 'PUBLISHED'"
                class="action-btn action-btn--submit"
                :disabled="actingId === selectedRelease.release_id"
                @click="onReleaseAction(selectedRelease.release_id, 'anchor')"
              >
                锚定
              </button>
              <button
                v-if="selectedRelease.status !== 'REVOKED'"
                class="action-btn action-btn--cancel"
                :disabled="actingId === selectedRelease.release_id"
                @click="onReleaseAction(selectedRelease.release_id, 'revoke')"
              >
                撤销
              </button>
            </div>
          </div>
          <div
            v-else
            class="placeholder placeholder--compact"
          >
            从固件列表选择一条记录
          </div>
        </PanelCard>

        <PanelCard title="创建访问授权">
          <div class="grant-form">
            <input
              v-model="grantForm.firmware_id"
              class="form-input"
              placeholder="固件 ID"
            >
            <select
              v-model="grantForm.scope_type"
              class="form-input"
            >
              <option value="campaign">
                按活动批量授权
              </option>
              <option value="model">
                按车型批量授权
              </option>
              <option value="vehicle">
                单车例外授权
              </option>
            </select>
            <select
              v-if="grantForm.scope_type === 'campaign'"
              v-model="grantForm.campaign_id"
              class="form-input"
            >
              <option value="">
                选择活动
              </option>
              <option
                v-for="camp in grantCampaignOptions"
                :key="camp.campaign_id"
                :value="camp.campaign_id"
              >
                {{ camp.name || camp.campaign_id }}
              </option>
            </select>
            <input
              v-else-if="grantForm.scope_type === 'model'"
              v-model="grantForm.target_model"
              class="form-input"
              placeholder="目标车型"
            >
            <input
              v-else
              v-model="grantForm.vehicle_id"
              class="form-input"
              placeholder="车辆 ID（例外）"
            >
            <button
              class="action-btn action-btn--submit"
              :disabled="granting || !canCreateGrant"
              @click="onCreateGrant"
            >
              {{ granting ? '授权中...' : '创建批量授权' }}
            </button>
          </div>
        </PanelCard>

        <PanelCard title="创建 OTA 活动">
          <div class="grant-form">
            <input
              v-model="campaignForm.name"
              class="form-input"
              placeholder="活动名称"
            >
            <input
              v-model="campaignForm.release_id"
              class="form-input"
              placeholder="关联固件 ID"
            >
            <select
              v-model="campaignForm.strategy"
              class="form-input"
            >
              <option value="IMMEDIATE">
                立即执行
              </option>
              <option value="STAGED">
                分批执行
              </option>
              <option value="SCHEDULED">
                定时执行
              </option>
            </select>
            <button
              class="action-btn action-btn--submit"
              :disabled="creatingCampaign || !campaignForm.release_id"
              @click="onCreateCampaign"
            >
              {{ creatingCampaign ? '创建中...' : '创建活动' }}
            </button>
          </div>
        </PanelCard>

        <PanelCard
          title="最新安装结果"
          :extra="latestOtaState.install_status || '无回执'"
        >
          <div class="detail-list">
            <div class="detail-row">
              <span>release_id</span><strong class="mono">{{ latestOtaState.release_id || '--' }}</strong>
            </div>
            <div class="detail-row">
              <span>install_status</span><strong>{{ latestOtaState.install_status || '--' }}</strong>
            </div>
            <div class="detail-row">
              <span>key_grant_id</span><strong class="mono">{{ latestOtaState.key_grant_id || '--' }}</strong>
            </div>
            <div class="detail-row">
              <span>key_delivery_mode</span><strong class="mono">{{ latestOtaState.key_delivery_mode || '--' }}</strong>
            </div>
            <div class="detail-row">
              <span>gateway_key_algorithm</span><strong class="mono">{{ latestOtaState.gateway_key_algorithm || '--' }}</strong>
            </div>
            <div class="detail-row">
              <span>gateway_key_unwrap_status</span><strong>{{ latestOtaState.gateway_key_unwrap_status || '--' }}</strong>
            </div>
            <div class="detail-row">
              <span>chunk/hash</span><strong>{{ `${latestOtaState.chunk_decryption_status || '--'} / ${latestOtaState.chunk_count ?? 0}` }}</strong>
            </div>
            <div class="detail-row">
              <span>package_decryption_status</span><strong>{{ latestOtaState.package_decryption_status || '--' }}</strong>
            </div>
            <div class="detail-row">
              <span>canonical_evidence_id</span><strong class="mono">{{ latestOtaState.canonical_evidence_id || latestOtaState.evidence_id || '--' }}</strong>
            </div>
            <div class="detail-row">
              <span>canonical_evidence_status</span><strong>{{ latestOtaState.canonical_evidence_status || '--' }}</strong>
            </div>
            <div class="detail-row">
              <span>wrapper_audit_status</span><strong>{{ latestOtaState.wrapper_audit_status || 'NOT_USED' }}</strong>
            </div>
            <div class="detail-row">
              <span>anchor_status</span><strong>{{ latestOtaState.anchor_status || '--' }}</strong>
            </div>
            <div class="detail-row">
              <span>tx_hash</span><strong class="mono">{{ latestOtaState.anchor_tx_hash || latestOtaState.tx_hash || '--' }}</strong>
            </div>
            <div class="detail-row">
              <span>block_number</span><strong>{{ latestOtaState.anchor_block_number ?? latestOtaState.block_number ?? '--' }}</strong>
            </div>
            <div class="detail-row">
              <span>reject_reason</span><strong>{{ latestOtaState.last_error || '--' }}</strong>
            </div>
          </div>
        </PanelCard>
      </div>
    </template>
  </DashboardLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, reactive, watch } from 'vue'
import { useRouter } from 'vue-router'
import DashboardLayout from '@/layouts/DashboardLayout.vue'
import PanelCard from '@/components/panel/PanelCard.vue'
import AppIcon from '@/components/common/AppIcon.vue'
import * as otaApi from '@/api/ota'
import * as gatewayApi from '@/api/gateway'
import { campaignService } from '@/services/ota.service'
import type { FirmwareRelease, OtaCampaign, FirmwareStatus, CampaignStatus, AccessGrant } from '@/types/api/ota'

const router = useRouter()

// --- 文件上传 ---
const fileInputRef = ref<HTMLInputElement | null>(null)
const selectedFile = ref<File | null>(null)
const dragOver = ref(false)
const uploading = ref(false)
const uploadProgress = ref(0)
const uploadResult = ref<{ type: 'success' | 'error'; message: string } | null>(null)
const uploadForm = reactive({
  release_id: '',
  version: '',
  publisher: '',
  target_model: '',
  target_vehicle: '',
  min_upgrade_version: '',
  encryption_mode: ''
})

const canUpload = computed(() =>
  !!(uploadForm.release_id && uploadForm.version && uploadForm.publisher && selectedFile.value)
)

function openFilePicker() {
  fileInputRef.value?.click()
}

function onFileChange(e: Event) {
  const input = e.target as HTMLInputElement
  if (input.files?.[0]) {
    selectedFile.value = input.files[0]
    // 自动填充 release_id
    if (!uploadForm.release_id) {
      const nameWithoutExt = input.files[0].name.replace(/\.(bin|img|zip|tar|tar\.gz)$/i, '')
      uploadForm.release_id = `FW-${Date.now().toString(36).toUpperCase()}`
    }
    uploadResult.value = null
  }
}

function onFileDrop(e: DragEvent) {
  dragOver.value = false
  if (e.dataTransfer?.files[0]) {
    selectedFile.value = e.dataTransfer.files[0]
    if (!uploadForm.release_id) {
      uploadForm.release_id = `FW-${Date.now().toString(36).toUpperCase()}`
    }
    uploadResult.value = null
  }
}

function clearFile() {
  selectedFile.value = null
  uploadProgress.value = 0
  uploadResult.value = null
  if (fileInputRef.value) fileInputRef.value.value = ''
}

async function handleUpload() {
  if (!canUpload.value || !selectedFile.value) return
  uploading.value = true
  uploadProgress.value = 0
  uploadResult.value = null

  const formData = new FormData()
  formData.append('file', selectedFile.value)
  formData.append('release_id', uploadForm.release_id)
  formData.append('version', uploadForm.version)
  formData.append('publisher', uploadForm.publisher)
  if (uploadForm.target_model) formData.append('target_model', uploadForm.target_model)
  if (uploadForm.target_vehicle) formData.append('target_vehicle', uploadForm.target_vehicle)
  if (uploadForm.min_upgrade_version) formData.append('min_upgrade_version', uploadForm.min_upgrade_version)
  if (uploadForm.encryption_mode) formData.append('encryption_mode', uploadForm.encryption_mode)

  // 模拟进度（后端没有流式进度回调）
  const progressTimer = setInterval(() => {
    if (uploadProgress.value < 90) uploadProgress.value += Math.random() * 15
  }, 300)

  try {
    const result = await otaApi.uploadFirmware(formData)
    clearInterval(progressTimer)
    uploadProgress.value = 100
    uploadResult.value = { type: 'success', message: `固件 ${result.release_id} 上传成功` }
    releases.value = [result, ...releases.value]
    selectedReleaseId.value = result.release_id
    // 清空表单
    clearFile()
    uploadForm.release_id = ''
    uploadForm.version = ''
    uploadForm.publisher = ''
    uploadForm.target_model = ''
    uploadForm.target_vehicle = ''
    uploadForm.min_upgrade_version = ''
    uploadForm.encryption_mode = ''
  } catch (err: any) {
    clearInterval(progressTimer)
    uploadProgress.value = 0
    const msg = err?.response?.data?.message || err?.message || '上传失败'
    uploadResult.value = { type: 'error', message: msg }
  } finally {
    uploading.value = false
  }
}

// --- 原有状态 ---

const loading = ref(true)
const refreshing = ref(false)
const releases = ref<FirmwareRelease[]>([])
const campaigns = ref<OtaCampaign[]>([])
const activeFilter = ref<'all' | FirmwareStatus>('all')
const actingId = ref<string | null>(null)
const granting = ref(false)
const creatingCampaign = ref(false)
const selectedReleaseId = ref<string | null>(null)
const cockpitState = ref<gatewayApi.SimulatorCockpitState | null>(null)

const grantForm = reactive<AccessGrant>({
  firmware_id: '',
  scope_type: 'campaign',
  campaign_id: '',
  target_model: '',
  vehicle_id: ''
})
const campaignForm = reactive({ name: '', release_id: '', strategy: 'IMMEDIATE' as const })

const filterTabs = [
  { label: '全部', value: 'all' as const },
  { label: '已上传', value: 'UPLOADED' as const },
  { label: '已发布', value: 'PUBLISHED' as const },
  { label: '已锚定', value: 'ANCHORED' as const },
  { label: '已撤销', value: 'REVOKED' as const }
]

const filteredReleases = computed(() => {
  if (activeFilter.value === 'all') return releases.value
  return releases.value.filter(r => r.status === activeFilter.value)
})

const publishedCount = computed(() => releases.value.filter(r => r.status === 'PUBLISHED').length)
const anchoredCount = computed(() => releases.value.filter(r => r.status === 'ANCHORED').length)
const revokedCount = computed(() => releases.value.filter(r => r.status === 'REVOKED').length)
const activeCampaignCount = computed(() => campaigns.value.filter(c => c.status === 'STARTED').length)
const uploadedCount = computed(() => releases.value.filter(r => r.status === 'UPLOADED').length)
const selectedRelease = computed(() => releases.value.find(r => r.release_id === selectedReleaseId.value) ?? null)
const grantCampaignOptions = computed(() => campaigns.value.filter(c => c.release_id === grantForm.firmware_id))
const latestOtaState = computed(() => (cockpitState.value?.ota ?? {}) as gatewayApi.GatewayCockpitOtaState)
const canCreateGrant = computed(() => {
  if (!grantForm.firmware_id) return false
  if (grantForm.scope_type === 'campaign') return !!grantForm.campaign_id
  if (grantForm.scope_type === 'model') return !!grantForm.target_model
  return !!grantForm.vehicle_id
})
const workflowSteps = computed(() => [
  { key: 'uploaded', label: '上传', value: uploadedCount.value, filter: 'UPLOADED' as const, icon: 'upload', tone: uploadedCount.value > 0 ? 'active' : 'idle' },
  { key: 'published', label: '发布', value: publishedCount.value, filter: 'PUBLISHED' as const, icon: 'rocket', tone: publishedCount.value > 0 ? 'active' : 'idle' },
  { key: 'anchored', label: '锚定', value: anchoredCount.value, filter: 'ANCHORED' as const, icon: 'link', tone: anchoredCount.value > 0 ? 'ok' : 'idle' },
  { key: 'grant', label: '授权', value: canCreateGrant.value ? 1 : 0, filter: 'all' as const, icon: 'key', tone: canCreateGrant.value ? 'active' : 'idle' },
  { key: 'campaign', label: '活动', value: activeCampaignCount.value, filter: 'all' as const, icon: 'activity', tone: activeCampaignCount.value > 0 ? 'ok' : 'idle' },
])
function goBack(): void { router.push('/dashboard') }

function selectRelease(rel: FirmwareRelease): void {
  selectedReleaseId.value = selectedReleaseId.value === rel.release_id ? null : rel.release_id
}

function formatFileSize(bytes: number): string {
  if (!bytes) return '--'
  if (bytes < 1024) return `${bytes} B`
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`
  if (bytes < 1024 * 1024 * 1024) return `${(bytes / 1024 / 1024).toFixed(1)} MB`
  return `${(bytes / 1024 / 1024 / 1024).toFixed(2)} GB`
}

function releaseStatusLabel(status: FirmwareStatus): string {
  const labels: Record<FirmwareStatus, string> = { UPLOADED: '已上传', PUBLISHED: '已发布', ANCHORED: '已锚定', PARTIAL: '部分', REVOKED: '已撤销' }
  return labels[status] ?? status
}

function releaseStatusStyle(status: FirmwareStatus): Record<string, string> {
  const styles: Record<FirmwareStatus, { color: string; border: string }> = {
    UPLOADED: { color: '#4A9EFF', border: 'rgba(74,158,255,0.4)' },
    PUBLISHED: { color: '#22C55E', border: 'rgba(34,197,94,0.4)' },
    ANCHORED: { color: '#22C55E', border: 'rgba(34,197,94,0.4)' },
    PARTIAL: { color: '#F59E0B', border: 'rgba(245,158,11,0.4)' },
    REVOKED: { color: '#EF4444', border: 'rgba(239,68,68,0.4)' }
  }
  const s = styles[status] ?? styles.UPLOADED
  return { color: s.color, borderColor: s.border }
}

function campaignStatusStyle(status: CampaignStatus): Record<string, string> {
  const styles: Record<CampaignStatus, { color: string; border: string }> = {
    CREATED: { color: '#4A9EFF', border: 'rgba(74,158,255,0.4)' },
    STARTED: { color: '#22C55E', border: 'rgba(34,197,94,0.4)' },
    PAUSED: { color: '#F59E0B', border: 'rgba(245,158,11,0.4)' },
    COMPLETED: { color: '#888888', border: 'rgba(136,136,136,0.4)' },
    REVOKED: { color: '#EF4444', border: 'rgba(239,68,68,0.4)' },
    FAILED: { color: '#EF4444', border: 'rgba(239,68,68,0.4)' },
    UNKNOWN: { color: '#78909C', border: 'rgba(120,144,156,0.4)' }
  }
  const s = styles[status] ?? styles.CREATED
  return { color: s.color, borderColor: s.border }
}

async function loadAll(): Promise<void> {
  const [relRes, campRes, cockpitRes] = await Promise.allSettled([
    otaApi.getReleases(),
    campaignService.list(),
    gatewayApi.getSimulatorCockpitState()
  ])
  if (relRes.status === 'fulfilled') releases.value = relRes.value
  if (campRes.status === 'fulfilled') campaigns.value = campRes.value
  if (cockpitRes.status === 'fulfilled') cockpitState.value = cockpitRes.value
}

async function onRefresh(): Promise<void> {
  if (refreshing.value) return
  refreshing.value = true
  try { await loadAll() } finally { refreshing.value = false }
}

async function onReleaseAction(releaseId: string, action: 'publish' | 'anchor' | 'revoke' | 'delete'): Promise<void> {
  actingId.value = releaseId
  try {
    if (action === 'publish') {
      const updated = await otaApi.publishRelease(releaseId)
      updateRelease(updated)
    } else if (action === 'anchor') {
      await otaApi.anchorRelease(releaseId)
      const updated = await otaApi.getReleaseDetail(releaseId)
      updateRelease(updated)
    } else if (action === 'revoke') {
      const updated = await otaApi.revokeRelease(releaseId)
      updateRelease(updated)
    } else if (action === 'delete') {
      await otaApi.deleteRelease(releaseId)
      releases.value = releases.value.filter(r => r.release_id !== releaseId)
      if (selectedReleaseId.value === releaseId) selectedReleaseId.value = null
    }
  } catch (err) {
    console.error(`固件${action}失败:`, err)
  } finally {
    actingId.value = null
  }
}

function updateRelease(updated: FirmwareRelease): void {
  const idx = releases.value.findIndex(r => r.release_id === updated.release_id)
  if (idx >= 0) releases.value[idx] = updated
}

async function onCampaignAction(campaignId: string, action: 'start' | 'pause' | 'revoke'): Promise<void> {
  actingId.value = campaignId
  try {
    let updated: OtaCampaign
    if (action === 'start') updated = await campaignService.start(campaignId)
    else if (action === 'pause') updated = await campaignService.pause(campaignId)
    else updated = await campaignService.revoke(campaignId)
    const idx = campaigns.value.findIndex(c => c.campaign_id === campaignId)
    if (idx >= 0) campaigns.value[idx] = updated
  } catch (err) {
    console.error(`活动${action}失败:`, err)
  } finally {
    actingId.value = null
  }
}

async function onCreateGrant(): Promise<void> {
  if (!canCreateGrant.value) return
  granting.value = true
  try {
    await otaApi.createAccessGrant({
      firmware_id: grantForm.firmware_id,
      scope_type: grantForm.scope_type,
      campaign_id: grantForm.scope_type === 'campaign' ? grantForm.campaign_id : undefined,
      target_model: grantForm.scope_type === 'model' ? grantForm.target_model : undefined,
      vehicle_id: grantForm.scope_type === 'vehicle' ? grantForm.vehicle_id : undefined
    })
    if (grantForm.scope_type === 'campaign') grantForm.campaign_id = ''
    if (grantForm.scope_type === 'model') grantForm.target_model = selectedRelease.value?.target_model ?? ''
    if (grantForm.scope_type === 'vehicle') grantForm.vehicle_id = ''
  } catch (err) {
    console.error('创建授权失败:', err)
  } finally {
    granting.value = false
  }
}

async function onCreateCampaign(): Promise<void> {
  if (!campaignForm.name || !campaignForm.release_id) return
  creatingCampaign.value = true
  try {
    const created = await campaignService.create({
      name: campaignForm.name,
      release_id: campaignForm.release_id,
      strategy: campaignForm.strategy
    } as any)
    if (created) campaigns.value = [created, ...campaigns.value]
    campaignForm.name = ''
    campaignForm.release_id = ''
    campaignForm.strategy = 'IMMEDIATE'
  } catch (err) {
    console.error('创建活动失败:', err)
  } finally {
    creatingCampaign.value = false
  }
}

onMounted(async () => {
  loading.value = true
  try { await loadAll() } finally { loading.value = false }
})

watch(selectedRelease, (rel) => {
  if (!rel) return
  grantForm.firmware_id = rel.release_id
  grantForm.target_model = rel.target_model || ''
  campaignForm.release_id = rel.release_id
})
</script>

<style lang="scss" scoped>
@use '@/styles/variables' as *;
@use '@/styles/mixins' as *;

.ota-release {
  &__left, &__center, &__right {
    @include flex(column, flex-start, stretch);
    gap: $spacing-sm; height: 100%; padding: $spacing-sm;
    overflow-y: auto; @include custom-scrollbar;
  }
  &__center { gap: $spacing-md; }
}

.topbar { @include flex(row, space-between, center); gap: $spacing-sm; }

.workflow-strip {
  display: grid;
  grid-template-columns: repeat(5, minmax(0, 1fr));
  gap: $spacing-xs;
}

.workflow-step {
  @include flex(row, flex-start, center);
  gap: 7px;
  min-height: 42px;
  padding: 0 10px;
  border: 1px solid $border-subtle;
  border-radius: $radius-sm;
  background: $bg-raised;
  color: $text-tertiary;
  cursor: pointer;
  min-width: 0;
  transition: all $transition-fast;

  &:hover {
    border-color: $border-strong;
    color: $text-secondary;
    background: $bg-hover;
  }

  &.is-active {
    border-color: rgba($color-primary, 0.36);
    color: $color-primary;
    background: rgba($color-primary, 0.08);
  }

  &.is-ok {
    border-color: rgba($color-success, 0.32);
    color: $color-success;
    background: rgba($color-success, 0.06);
  }

  &__label {
    font-size: $font-size-xs;
    @include text-ellipsis(1);
  }

  &__value {
    margin-left: auto;
    font-family: $font-family-mono;
    font-size: $font-size-sm;
    color: $text-primary;
  }
}

.back-btn {
  @include flex(row, flex-start, center); gap: $spacing-xs;
  @include panel-bg; padding: $spacing-xs $spacing-md;
  border: 1px solid $border-color; border-radius: $radius-sm;
  color: $color-primary; font-size: $font-size-xs; cursor: pointer;
  transition: $transition-base;
  &__arrow { font-size: $font-size-lg; line-height: 1; }
  &:hover { background: rgba($color-primary, 0.12); }
}

.refresh-btn {
  @include flex(row, flex-start, center); gap: $spacing-xs;
  @include panel-bg; padding: $spacing-xs $spacing-md;
  border: 1px solid $border-color; border-radius: $radius-sm;
  color: $color-success; font-size: $font-size-xs; cursor: pointer;
  transition: $transition-base;
  &__icon { display: inline-block; font-size: $font-size-sm; line-height: 1; }
  &__icon.is-spinning { animation: spin 0.8s linear infinite; }
  &:hover:not(:disabled) { background: rgba($color-success, 0.12); }
  &:disabled { opacity: 0.5; cursor: not-allowed; }
}

.summary-grid { display: grid; grid-template-columns: 1fr 1fr; gap: $spacing-sm; }

.summary-item {
  @include flex(column, center, center); gap: 4px; padding: $spacing-sm;
  background: rgba($color-primary, 0.04); border: 1px solid $border-color; border-radius: $radius-sm;
  &__label { font-size: $font-size-xs; color: $text-tertiary; }
  &__value {
    font-family: $font-family-mono; font-size: $font-size-xl;
    color: $color-primary;
    &--success { color: $color-success; }
    &--warning { color: $color-warning; }
  }
}

.filter-row {
  @include flex(row, flex-start, center, $wrap: wrap); gap: $spacing-xs;
  padding-bottom: $spacing-sm; margin-bottom: $spacing-sm;
  border-bottom: 1px solid $border-color;
}

.filter-tab {
  padding: $spacing-xs $spacing-md; background: rgba(255, 255, 255, 0.02);
  border: 1px solid $border-color; border-radius: $radius-sm;
  color: $text-tertiary; font-size: $font-size-xs; cursor: pointer;
  transition: $transition-base;
  &:hover { color: $color-primary; border-color: $border-color-active; }
  &.is-active { color: $color-primary; border-color: $color-primary; background: rgba($color-primary, 0.1); }
}

.release-table {
  @include flex(column, flex-start, stretch); gap: 2px;
  &__head {
    @include flex(row, flex-start, center); gap: $spacing-xs;
    padding: $spacing-xs $spacing-sm; background: rgba($color-primary, 0.08);
    border-radius: $radius-sm; border-left: 2px solid $color-primary;
    font-size: $font-size-xs; color: $color-primary; font-weight: 600;
  }
  &__body { @include flex(column, flex-start, stretch); gap: 2px; max-height: 100%; overflow-y: auto; @include custom-scrollbar; }
  &__row {
    @include flex(row, flex-start, center); gap: $spacing-xs;
    padding: $spacing-xs $spacing-sm; background: rgba(255, 255, 255, 0.02);
    border-radius: $radius-sm; border-left: 2px solid $border-color;
    cursor: pointer;
    transition: $transition-base;
    &:hover { background: rgba($color-primary, 0.05); border-left-color: $color-primary; }
    &.is-selected {
      background: rgba($color-primary, 0.09);
      border-left-color: $color-primary;
      box-shadow: inset 0 0 0 1px rgba($color-primary, 0.16);
    }
  }
  &__col {
    @include text-ellipsis(1); font-size: $font-size-xs; color: $text-secondary; min-width: 0;
    &--id { flex: 1.4; font-family: $font-family-mono; }
    &--ver { flex: 0.8; }
    &--model { flex: 0.8; }
    &--size { flex: 0.8; font-family: $font-family-mono; }
    &--status { flex: 0.8; }
    &--actions { flex: 1.4; @include flex(row, flex-start, center); gap: 4px; }
  }
}

.campaign-list {
  @include flex(column, flex-start, stretch); gap: $spacing-xs;
  &__item {
    @include flex(column, flex-start, stretch); gap: $spacing-xs; padding: $spacing-sm;
    background: rgba(255, 255, 255, 0.02); border-radius: $radius-sm; border-left: 2px solid $border-color;
  }
  &__header { @include flex(row, space-between, center); gap: $spacing-xs; }
  &__id { font-family: $font-family-mono; font-size: $font-size-xs; color: $text-primary; @include text-ellipsis(1); min-width: 0; }
  &__meta { @include flex(row, space-between, center); font-size: $font-size-xs; color: $text-tertiary; }
  &__actions { @include flex(row, flex-start, center); gap: 4px; }
}

.status-badge {
  display: inline-flex; align-items: center; padding: 1px $spacing-sm;
  font-size: $font-size-xs; border: 1px solid; border-radius: $radius-full;
  white-space: nowrap; background: rgba(255, 255, 255, 0.03);
}

.mini-btn {
  padding: 2px $spacing-sm; font-size: $font-size-xs; border: 1px solid; border-radius: $radius-sm;
  cursor: pointer; transition: $transition-base; white-space: nowrap;
  &--ok { color: $color-success; border-color: rgba($color-success, 0.4); background: rgba($color-success, 0.06); &:hover:not(:disabled) { background: rgba($color-success, 0.15); } }
  &--warn { color: $color-warning; border-color: rgba($color-warning, 0.4); background: rgba($color-warning, 0.06); &:hover:not(:disabled) { background: rgba($color-warning, 0.15); } }
  &--danger { color: $color-danger; border-color: rgba($color-danger, 0.4); background: rgba($color-danger, 0.06); &:hover:not(:disabled) { background: rgba($color-danger, 0.15); } }
  &--anchor { color: #B388FF; border-color: rgba(179,136,255,0.4); background: rgba(179,136,255,0.06); &:hover:not(:disabled) { background: rgba(179,136,255,0.15); } }
  &:disabled { opacity: 0.5; cursor: not-allowed; }
}

.grant-form { @include flex(column, flex-start, stretch); gap: $spacing-xs; }

.release-focus {
  @include flex(column, flex-start, stretch);
  gap: $spacing-xs;

  &__id {
    font-family: $font-family-mono;
    font-size: $font-size-sm;
    color: $text-primary;
    @include text-ellipsis(1);
  }

  &__meta {
    @include flex(row, space-between, center);
    gap: $spacing-sm;
    color: $text-tertiary;
    font-size: $font-size-xs;
  }

  &__hash {
    padding: 7px 9px;
    border-radius: $radius-sm;
    background: rgba(0, 0, 0, 0.2);
    border: 1px solid $border-subtle;
    color: $text-muted;
    font-family: $font-family-mono;
    font-size: 10px;
    @include text-ellipsis(1);
  }

  &__actions {
    display: grid;
    grid-template-columns: repeat(3, minmax(0, 1fr));
    gap: $spacing-xs;
  }
}

.form-input {
  flex: 1; min-width: 0; padding: $spacing-xs $spacing-sm;
  background: rgba(0, 0, 0, 0.2); border: 1px solid $border-color; border-radius: $radius-sm;
  color: $text-primary; font-size: $font-size-xs; outline: none;
  &:focus { border-color: $color-primary; }
}

.action-btn {
  padding: $spacing-xs $spacing-md; border: 1px solid $border-color; border-radius: $radius-sm;
  font-size: $font-size-xs; cursor: pointer; transition: $transition-base;
  &--submit { color: $color-success; background: rgba($color-success, 0.08); border-color: rgba($color-success, 0.3); &:hover:not(:disabled) { background: rgba($color-success, 0.15); } &:disabled { opacity: 0.5; cursor: not-allowed; } }
}

.hint-box { @include flex(column, flex-start, stretch); gap: 4px; padding: $spacing-sm; p { margin: 0; font-size: $font-size-xs; color: $text-tertiary; line-height: 1.6; } }

.closure-list {
  @include flex(column, flex-start, stretch);
  gap: $spacing-xs;
}

.closure-item {
  @include flex(column, flex-start, stretch);
  gap: 4px;
  padding: $spacing-sm;
  border-radius: $radius-sm;
  border-left: 2px solid $border-color;
  background: rgba(255, 255, 255, 0.025);

  &.is-ok { border-left-color: rgba($color-success, 0.55); }
  &.is-planned { border-left-color: rgba($color-warning, 0.6); background: rgba($color-warning, 0.035); }

  &__head {
    @include flex(row, space-between, center);
    gap: $spacing-xs;

    strong {
      color: $text-primary;
      font-size: $font-size-xs;
    }

    span {
      padding: 1px 7px;
      border: 1px solid rgba($color-primary, 0.28);
      border-radius: $radius-full;
      color: $color-primary;
      font-family: $font-family-mono;
      font-size: 10px;
    }
  }

  p {
    margin: 0;
    color: $text-tertiary;
    font-size: $font-size-xs;
    line-height: 1.55;
  }

  code {
    color: $color-primary;
    font-family: $font-family-mono;
    font-size: 10px;
    word-break: break-all;
  }
}

// ===== 上传区域 =====
.upload-zone {
  position: relative;
  @include flex-center;
  min-height: 100px;
  padding: $spacing-lg;
  border: 2px dashed $border-color;
  border-radius: $radius-lg;
  background: rgba($color-primary, 0.02);
  cursor: pointer;
  transition: all 220ms ease;

  &:hover { border-color: $border-strong; background: rgba($color-primary, 0.05); }
  &.is-dragover {
    border-color: $color-primary;
    background: rgba($color-primary, 0.08);
    box-shadow: 0 0 0 4px $color-primary-muted;
  }
  &.is-uploading {
    pointer-events: none;
    opacity: 0.7;
  }

  &__input { display: none; }

  &__prompt {
    @include flex(column, center, center);
    gap: 8px;
    color: $text-tertiary;
  }

  &__title {
    font-size: $font-size-sm;
    font-weight: 600;
    color: $text-secondary;
  }

  &__hint {
    font-size: $font-size-xs;
    color: $text-muted;
  }

  &__file {
    @include flex(row, flex-start, center);
    gap: 10px;
    width: 100%;
    padding: 8px 12px;
    background: $bg-surface;
    border: 1px solid $border-strong;
    border-radius: $radius-md;
    color: $text-primary;
  }

  &__filename {
    flex: 1;
    font-family: $font-family-mono;
    font-size: $font-size-xs;
    @include text-ellipsis(1);
  }

  &__filesize {
    font-family: $font-family-mono;
    font-size: $font-size-xs;
    color: $text-muted;
  }

  &__clear {
    @include flex-center;
    width: 20px;
    height: 20px;
    background: rgba($color-danger, 0.1);
    border: 1px solid transparent;
    border-radius: 50%;
    color: $color-danger;
    cursor: pointer;
    font-size: 14px;
    line-height: 1;
    flex-shrink: 0;
    &:hover { background: $color-danger-muted; border-color: rgba($color-danger, 0.3); }
  }
}

.upload-form {
  margin-top: $spacing-sm;
  @include flex(column, flex-start, stretch);
  gap: $spacing-sm;

  &__grid {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: $spacing-xs;
  }

  &__actions {
    @include flex(row, flex-start, center);
    gap: $spacing-sm;
  }
}

.upload-progress {
  flex: 1;
  @include flex(row, flex-start, center);
  gap: 8px;

  &__bar {
    flex: 1;
    height: 6px;
    background: $bg-surface;
    border-radius: $radius-full;
    overflow: hidden;
  }

  &__fill {
    height: 100%;
    background: $gradient-accent;
    border-radius: $radius-full;
    transition: width 0.3s ease;
  }

  &__text {
    font-family: $font-family-mono;
    font-size: $font-size-xs;
    color: $color-primary;
    font-weight: 600;
    min-width: 32px;
  }
}

.action-btn--upload {
  color: #fff;
  background: $color-primary;
  border-color: $color-primary;
  @include flex(row, center, center);
  gap: 5px;
  &:hover:not(:disabled) { background: $color-primary-hover; }
  &:disabled { opacity: 0.5; cursor: not-allowed; }
}
.action-btn--cancel {
  color: $text-tertiary;
  background: transparent;
  border-color: $border-color;
  &:hover { color: $text-primary; border-color: $border-strong; }
}

.upload-result {
  margin-top: $spacing-sm;
  @include flex(row, flex-start, center);
  gap: 6px;
  padding: 8px 10px;
  border-radius: $radius-sm;
  font-size: $font-size-xs;

  &--success { color: $color-success; background: $color-success-muted; border: 1px solid rgba($color-success, 0.25); }
  &--error { color: $color-danger; background: $color-danger-muted; border: 1px solid rgba($color-danger, 0.25); }
}

.placeholder {
  @include flex-center; padding: $spacing-lg 0; font-size: $font-size-sm; color: $text-disabled;
  &--compact { padding: $spacing-md 0; font-size: $font-size-xs; }
}
.skeleton-box { @include flex(column, flex-start, stretch); gap: $spacing-sm; padding: $spacing-sm 0; }
.skeleton {
  height: 14px; border-radius: $radius-sm;
  background: linear-gradient(90deg, rgba($color-primary, 0.05) 0%, rgba($color-primary, 0.15) 50%, rgba($color-primary, 0.05) 100%);
  background-size: 200% 100%; animation: skeleton-shimmer 1.4s ease-in-out infinite;
  &--line { width: 100%; }
}

@keyframes skeleton-shimmer { 0% { background-position: 200% 0; } 100% { background-position: -200% 0; } }
@keyframes spin { to { transform: rotate(360deg); } }
</style>
