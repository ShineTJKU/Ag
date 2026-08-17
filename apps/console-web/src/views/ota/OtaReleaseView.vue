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

        <OpsStatusSummary
          title="Release Library"
          :pending="uploadedCount"
          :high-risk="revokedCount"
          :last-anchor-status="lastAnchorDisplay"
          :next-action="nextActionHint"
        />

        <PanelCard title="Operations">
          <div class="ops-actions">
            <button
              class="action-btn action-btn--upload"
              @click="openFilePicker"
            >
              <AppIcon
                name="cloud-upload"
                :size="13"
              />
              上传固件
            </button>
            <button
              class="action-btn action-btn--publish"
              :disabled="!selectedRelease || selectedRelease.status !== 'UPLOADED' || actingId === selectedRelease.release_id"
              @click="onReleaseAction(selectedRelease!.release_id, 'publish')"
            >
              发布固件
            </button>
            <button
              class="action-btn action-btn--campaign"
              :disabled="!selectedRelease || creatingCampaign"
              @click="onCreateCampaign"
            >
              创建活动
            </button>
          </div>
        </PanelCard>

        <PanelCard
          title="Release 统计"
          :extra="loading ? '加载中' : `${releases.length} 个`"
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
              <span class="summary-item__value summary-item__value--anchored">{{ anchoredCount }}</span>
            </div>
            <div class="summary-item">
              <span class="summary-item__label">已撤销</span>
              <span class="summary-item__value summary-item__value--warning">{{ revokedCount }}</span>
            </div>
          </div>
        </PanelCard>
      </div>
    </template>

    <template #center>
      <div class="ota-release__center">
        <!-- Hidden file input for upload -->
        <input
          ref="fileInputRef"
          type="file"
          accept=".bin,.img,.zip,.tar,.tar.gz"
          class="upload-zone__input"
          @change="onFileChange"
        >

        <!-- Upload dialog (shown when a file is selected) -->
        <PanelCard
          v-if="selectedFile || uploading"
          title="上传固件包"
        >
          <div
            class="upload-zone"
            :class="{ 'is-uploading': uploading }"
          >
            <div class="upload-zone__file">
              <AppIcon
                name="file"
                :size="18"
              />
              <span class="upload-zone__filename">{{ selectedFile?.name }}</span>
              <span class="upload-zone__filesize">{{ formatFileSize(selectedFile?.size ?? 0) }}</span>
              <button
                class="upload-zone__clear"
                @click.stop="clearFile"
              >
                x
              </button>
            </div>
          </div>

          <div class="upload-form">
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
                placeholder="发布者 *（OTA_PUBLISHER_...）"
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

        <!-- Release Table -->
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
              <span class="release-table__col release-table__col--status">状态</span>
              <span class="release-table__col release-table__col--vehicles">目标车辆</span>
              <span class="release-table__col release-table__col--anchor">锚定状态</span>
              <span class="release-table__col release-table__col--evidence">Evidence</span>
              <span class="release-table__col release-table__col--tx">Tx Hash</span>
              <span class="release-table__col release-table__col--blk">Block</span>
              <span class="release-table__col release-table__col--time">创建时间</span>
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
                <span class="release-table__col release-table__col--status">
                  <span
                    class="status-badge"
                    :style="releaseStatusStyle(rel.status)"
                  >{{ releaseStatusLabel(rel.status) }}</span>
                </span>
                <span class="release-table__col release-table__col--vehicles">
                  {{ rel.target_vehicle ? '1' : '--' }}
                </span>
                <span class="release-table__col release-table__col--anchor">
                  <AnchorStatusCell
                    :anchor-status="rel.status === 'ANCHORED' ? 'ANCHORED' : null"
                    :tx-hash="null"
                    :block-number="null"
                    :evidence-id="rel.merkle_root"
                  />
                </span>
                <span class="release-table__col release-table__col--evidence">
                  <EvidenceLink
                    v-if="rel.merkle_root"
                    :evidence-id="rel.merkle_root"
                  />
                  <span
                    v-else
                    class="text-muted"
                  >--</span>
                </span>
                <span class="release-table__col release-table__col--tx">
                  <span class="text-muted">--</span>
                </span>
                <span class="release-table__col release-table__col--blk">
                  <span class="text-muted">--</span>
                </span>
                <span class="release-table__col release-table__col--time">
                  <span class="text-muted">{{ rel.valid_from ? formatTimeShort(rel.valid_from) : '--' }}</span>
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

        <!-- Campaign Summary Table (center) -->
        <PanelCard
          title="活动汇总"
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
            class="release-table"
          >
            <div class="release-table__head">
              <span class="release-table__col release-table__col--id">Campaign ID</span>
              <span class="release-table__col release-table__col--ver">Release ID</span>
              <span class="release-table__col release-table__col--status">状态</span>
              <span class="release-table__col release-table__col--vehicles">目标车辆</span>
              <span class="release-table__col release-table__col--time">开始时间</span>
              <span class="release-table__col release-table__col--time">完成时间</span>
            </div>
            <div class="release-table__body">
              <div
                v-for="camp in campaigns"
                :key="camp.campaign_id"
                class="release-table__row"
                :class="{ 'is-selected': selectedCampaignId === camp.campaign_id }"
                @click="selectedCampaignId = camp.campaign_id"
              >
                <span
                  class="release-table__col release-table__col--id"
                  :title="camp.campaign_id"
                >{{ camp.campaign_id }}</span>
                <span class="release-table__col release-table__col--ver">{{ camp.release_id }}</span>
                <span class="release-table__col release-table__col--status">
                  <span
                    class="status-badge"
                    :style="campaignStatusStyle(camp.status)"
                  >{{ camp.status }}</span>
                </span>
                <span class="release-table__col release-table__col--vehicles">
                  {{ camp.target_vehicles?.length ?? '--' }}
                </span>
                <span class="release-table__col release-table__col--time">
                  <span class="text-muted">{{ camp.started_at ? formatTimeShort(camp.started_at) : '--' }}</span>
                </span>
                <span class="release-table__col release-table__col--time">
                  <span class="text-muted">{{ camp.completed_at ? formatTimeShort(camp.completed_at) : '--' }}</span>
                </span>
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

    <template #right>
      <div class="ota-release__right">
        <PanelCard
          title="Release 详情"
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

            <!-- Anchor status — derived from release status -->
            <div class="release-focus__section">
              <span class="release-focus__section-label">锚定状态</span>
              <AnchorStatusCell
                :anchor-status="selectedRelease.status === 'ANCHORED' ? 'ANCHORED' : null"
                :tx-hash="null"
                :block-number="null"
                :evidence-id="selectedRelease.merkle_root"
                size="md"
              />
            </div>

            <!-- Evidence link — using merkle_root as the closest evidence field -->
            <div
              v-if="selectedRelease.merkle_root"
              class="release-focus__section"
            >
              <span class="release-focus__section-label">Evidence</span>
              <EvidenceLink :evidence-id="selectedRelease.merkle_root" />
            </div>

            <div class="release-focus__detail-list">
              <div class="detail-row">
                <span>status</span><strong>{{ selectedRelease.status }}</strong>
              </div>
              <div class="detail-row">
                <span>target_model</span><strong>{{ selectedRelease.target_model || '--' }}</strong>
              </div>
              <div class="detail-row">
                <span>publisher</span><strong>{{ selectedRelease.publisher || '--' }}</strong>
              </div>
              <div class="detail-row">
                <span>valid_from</span><strong class="mono">{{ selectedRelease.valid_from || '--' }}</strong>
              </div>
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
                class="action-btn action-btn--anchor"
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

        <!-- Campaign list for selected release -->
        <PanelCard
          title="关联活动"
          :extra="selectedReleaseCampaigns.length ? `${selectedReleaseCampaigns.length} 个` : '0 个'"
        >
          <div
            v-if="selectedReleaseCampaigns.length"
            class="campaign-list"
          >
            <div
              v-for="camp in selectedReleaseCampaigns"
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
            class="placeholder placeholder--compact"
          >
            {{ selectedRelease ? '暂无关联活动' : '选择固件后查看关联活动' }}
          </div>
        </PanelCard>

        <!-- Create Campaign panel -->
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
import AnchorStatusCell from '@/components/workflow/AnchorStatusCell.vue'
import EvidenceLink from '@/components/workflow/EvidenceLink.vue'
import OpsStatusSummary from '@/components/workflow/OpsStatusSummary.vue'
import * as otaApi from '@/api/ota'
import { displayAnchorStatus } from '@/api/opsBusiness'
import { ApiError } from '@/api/http'
import { campaignService } from '@/services/ota.service'
import type { FirmwareRelease, OtaCampaign, FirmwareStatus, CampaignStatus } from '@/types/api/ota'

const router = useRouter()

// --- 文件上传 ---
const fileInputRef = ref<HTMLInputElement | null>(null)
const selectedFile = ref<File | null>(null)
const uploading = ref(false)
const uploadProgress = ref(0)
const uploadResult = ref<{ type: 'success' | 'error'; message: string } | null>(null)
const uploadForm = reactive({
  release_id: '',
  version: '',
  publisher: 'OTA_PUBLISHER_DEMO',
  target_model: 'AegisDrive Demo Vehicle',
  target_vehicle: 'VEHICLE_P0_002',
  min_upgrade_version: '',
  encryption_mode: 'aes-256-gcm'
})

const canUpload = computed(() =>
  !!(
    uploadForm.release_id &&
    uploadForm.version &&
    uploadForm.publisher.startsWith('OTA_PUBLISHER_') &&
    selectedFile.value
  )
)

function openFilePicker() {
  fileInputRef.value?.click()
}

function onFileChange(e: Event) {
  const input = e.target as HTMLInputElement
  if (input.files?.[0]) {
    selectedFile.value = input.files[0]
    if (!uploadForm.release_id) {
      uploadForm.release_id = `FW-${Date.now().toString(36).toUpperCase()}`
    }
    if (!uploadForm.version) {
      uploadForm.version = `v-demo-${new Date().toISOString().slice(0, 10).replace(/-/g, '')}`
    }
    if (!uploadForm.publisher) uploadForm.publisher = 'OTA_PUBLISHER_DEMO'
    if (!uploadForm.target_model) uploadForm.target_model = 'AegisDrive Demo Vehicle'
    if (!uploadForm.target_vehicle) uploadForm.target_vehicle = 'VEHICLE_P0_002'
    if (!uploadForm.encryption_mode) uploadForm.encryption_mode = 'aes-256-gcm'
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
    clearFile()
    uploadForm.release_id = ''
    uploadForm.version = ''
    uploadForm.publisher = 'OTA_PUBLISHER_DEMO'
    uploadForm.target_model = 'AegisDrive Demo Vehicle'
    uploadForm.target_vehicle = 'VEHICLE_P0_002'
    uploadForm.min_upgrade_version = ''
    uploadForm.encryption_mode = 'aes-256-gcm'
  } catch (err: any) {
    clearInterval(progressTimer)
    uploadProgress.value = 0
    const msg = err?.response?.data?.message || err?.message || '上传失败'
    uploadResult.value = { type: 'error', message: msg }
  } finally {
    uploading.value = false
  }
}

// --- State ---
const loading = ref(true)
const refreshing = ref(false)
const releases = ref<FirmwareRelease[]>([])
const campaigns = ref<OtaCampaign[]>([])
const activeFilter = ref<'all' | FirmwareStatus>('all')
const actingId = ref<string | null>(null)
const creatingCampaign = ref(false)
const selectedReleaseId = ref<string | null>(null)
const selectedCampaignId = ref<string | null>(null)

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
const uploadedCount = computed(() => releases.value.filter(r => r.status === 'UPLOADED').length)
const selectedRelease = computed(() => releases.value.find(r => r.release_id === selectedReleaseId.value) ?? null)

const selectedReleaseCampaigns = computed(() => {
  if (!selectedRelease.value) return []
  return campaigns.value.filter(c => c.release_id === selectedRelease.value!.release_id)
})

// Honest anchor status: derived from release status field only
const lastAnchorDisplay = computed(() => {
  for (let i = releases.value.length - 1; i >= 0; i--) {
    const rel = releases.value[i]
    if (rel.status === 'ANCHORED') {
      return displayAnchorStatus('ANCHORED', null, null)
    }
  }
  return null
})

const nextActionHint = computed(() => {
  if (uploadedCount.value > 0) return 'Publish pending releases'
  if (publishedCount.value > 0 && anchoredCount.value < publishedCount.value) return 'Anchor published releases'
  if (revokedCount.value > 0) return 'Review revoked releases'
  return 'Upload new release'
})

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

function formatTimeShort(iso: string): string {
  if (!iso) return '--'
  const d = new Date(iso)
  return `${d.getMonth() + 1}/${d.getDate()} ${d.getHours().toString().padStart(2, '0')}:${d.getMinutes().toString().padStart(2, '0')}`
}

function truncateHash(hash: string): string {
  if (hash.length <= 16) return hash
  return hash.slice(0, 8) + '...' + hash.slice(-8)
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
  const [relRes, campRes] = await Promise.allSettled([
    otaApi.getReleases(),
    campaignService.list(),
  ])
  if (relRes.status === 'fulfilled') releases.value = relRes.value
  if (campRes.status === 'fulfilled') campaigns.value = campRes.value
}

async function onRefresh(): Promise<void> {
  if (refreshing.value) return
  refreshing.value = true
  try { await loadAll() } finally { refreshing.value = false }
}

async function onReleaseAction(releaseId: string, action: 'publish' | 'anchor' | 'revoke' | 'delete'): Promise<void> {
  // 撤销 / 删除为关键且不可逆操作，需二次确认
  if (action === 'revoke' && !window.confirm(`确认撤销固件 ${releaseId}？此操作将使该固件无法再被分发。`)) return
  if (action === 'delete' && !window.confirm(`确认删除固件 ${releaseId}？此操作不可恢复。`)) return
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
    showError(err, `固件${action}失败`)
  } finally {
    actingId.value = null
  }
}

/**
 * 统一展示操作失败信息（reason_code + message）
 *
 * 优先从 ApiError 取 code/message；兼容原始 axios 错误的 response.data 结构。
 */
function showError(err: unknown, prefix = '操作失败'): void {
  console.error(`${prefix}:`, err)
  if (err instanceof ApiError) {
    alert(`${prefix} [${err.code}]: ${err.message}`)
    return
  }
  const anyErr = err as { code?: string; message?: string; response?: { data?: { code?: string; message?: string } } }
  const reasonCode = anyErr?.code || anyErr?.response?.data?.code || 'UNKNOWN'
  const message = anyErr?.message || anyErr?.response?.data?.message || '操作失败'
  alert(`${prefix} [${reasonCode}]: ${message}`)
}

function updateRelease(updated: FirmwareRelease): void {
  const idx = releases.value.findIndex(r => r.release_id === updated.release_id)
  if (idx >= 0) releases.value[idx] = updated
}

async function onCampaignAction(campaignId: string, action: 'start' | 'pause' | 'revoke'): Promise<void> {
  // 撤销活动为关键操作，需二次确认
  if (action === 'revoke' && !window.confirm(`确认撤销活动 ${campaignId}？`)) return
  actingId.value = campaignId
  try {
    let updated: OtaCampaign
    if (action === 'start') updated = await campaignService.start(campaignId)
    else if (action === 'pause') updated = await campaignService.pause(campaignId)
    else updated = await campaignService.revoke(campaignId)
    const idx = campaigns.value.findIndex(c => c.campaign_id === campaignId)
    if (idx >= 0) campaigns.value[idx] = updated
  } catch (err) {
    showError(err, `活动${action}失败`)
  } finally {
    actingId.value = null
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
    showError(err, '创建活动失败')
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

.ops-actions {
  @include flex(column, flex-start, stretch);
  gap: $spacing-xs;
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
    &--anchored { color: $color-success; }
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
    &--ver { flex: 0.7; }
    &--model { flex: 0.7; }
    &--size { flex: 0.6; font-family: $font-family-mono; }
    &--status { flex: 0.7; }
    &--vehicles { flex: 0.6; font-family: $font-family-mono; }
    &--anchor { flex: 1; }
    &--evidence { flex: 0.9; }
    &--tx { flex: 0.9; }
    &--blk { flex: 0.5; font-family: $font-family-mono; }
    &--time { flex: 0.8; }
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

  &__section {
    @include flex(column, flex-start, stretch);
    gap: 4px;
    padding-top: $spacing-xs;
    border-top: 1px dashed $border-color;
  }

  &__section-label {
    font-size: 10px;
    color: $text-muted;
    text-transform: uppercase;
    letter-spacing: 0.5px;
  }

  &__detail-list {
    @include flex(column, flex-start, stretch);
    gap: $spacing-xs;
    padding-top: $spacing-xs;
    border-top: 1px dashed $border-color;
  }

  &__actions {
    display: grid;
    grid-template-columns: repeat(3, minmax(0, 1fr));
    gap: $spacing-xs;
    padding-top: $spacing-xs;
    border-top: 1px dashed $border-color;
  }
}

.detail-row {
  @include flex(row, space-between, center);
  gap: $spacing-xs;

  span {
    font-size: $font-size-xs;
    color: $text-tertiary;
  }

  strong {
    font-size: $font-size-xs;
    color: $text-secondary;
  }
}

.mono {
  font-family: $font-family-mono;
}

.mono-sm {
  font-family: $font-family-mono;
  font-size: 10px;
  color: $text-secondary;
}

.text-muted {
  font-size: $font-size-xs;
  color: $text-disabled;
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
  @include flex(row, center, center); gap: 5px;

  &--submit { color: $color-success; background: rgba($color-success, 0.08); border-color: rgba($color-success, 0.3); &:hover:not(:disabled) { background: rgba($color-success, 0.15); } &:disabled { opacity: 0.5; cursor: not-allowed; } }
  &--cancel { color: $text-tertiary; background: transparent; border-color: $border-color; &:hover { color: $text-primary; border-color: $border-strong; } }
  &--upload {
    color: #fff; background: $color-primary; border-color: $color-primary;
    &:hover:not(:disabled) { background: $color-primary-hover; }
    &:disabled { opacity: 0.5; cursor: not-allowed; }
  }
  &--publish {
    color: $color-success; background: rgba($color-success, 0.08); border-color: rgba($color-success, 0.3);
    &:hover:not(:disabled) { background: rgba($color-success, 0.15); }
    &:disabled { opacity: 0.5; cursor: not-allowed; }
  }
  &--campaign {
    color: $color-primary; background: rgba($color-primary, 0.08); border-color: rgba($color-primary, 0.3);
    &:hover:not(:disabled) { background: rgba($color-primary, 0.15); }
    &:disabled { opacity: 0.5; cursor: not-allowed; }
  }
  &--anchor {
    color: #B388FF; background: rgba(179,136,255,0.06); border-color: rgba(179,136,255,0.3);
    &:hover:not(:disabled) { background: rgba(179,136,255,0.15); }
    &:disabled { opacity: 0.5; cursor: not-allowed; }
  }
}

// ===== 上传区域 =====
.upload-zone {
  position: relative;
  @include flex-center;
  min-height: 60px;
  padding: $spacing-sm $spacing-md;
  border: 2px dashed $border-color;
  border-radius: $radius-lg;
  background: rgba($color-primary, 0.02);
  transition: all 220ms ease;

  &.is-uploading {
    pointer-events: none;
    opacity: 0.7;
  }

  &__input { display: none; }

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
