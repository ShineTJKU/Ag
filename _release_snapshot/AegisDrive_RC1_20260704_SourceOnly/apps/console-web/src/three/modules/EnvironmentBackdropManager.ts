import * as THREE from 'three'
import { logger } from '@/utils/logger'

/**
 * 智能网联汽车城市道路数字孪生测试场
 *
 * 层次结构：
 *   cityRoadEnvironmentRoot
 *     ├── roadRoot           — 深蓝沥青路面 + 车道标线
 *     ├── sidewalkRoot       — 两侧人行道
 *     ├── buildingRoot       — 远景低饱和城市楼宇 (12~18栋)
 *     ├── roadsideUnitRoot   — 路灯 / RSU / 信号灯
 *     └── subtleTechLineRoot — 低亮度青蓝科技线
 *
 * 强约束：不修改 vehicleRoot / camera / controls / labels / UI / 业务逻辑。
 * 不使用外部素材，所有元素为 Three.js 原生几何体程序化生成。
 */

// ============ 视觉参数（集中可调） ============

const ROAD_COLOR = 0x080e18
const ROAD_ROUGHNESS = 0.82
const ROAD_METALNESS = 0.12
const ROAD_LENGTH = 120       // 道路总长（±60）
const ROAD_WIDTH = 8.5        // 道路宽度（4车道）
const MARKING_COLOR = 0x1b8faa
const MARKING_OPACITY = 0.28
const MARKING_WIDTH = 0.15

const SIDEWALK_COLOR = 0x0c121a
const SIDEWALK_ROUGHNESS = 0.7
const SIDEWALK_ELEVATION = 0.12
const SIDEWALK_WIDTH = 1.8

const BUILDING_MIN_DIST = 9
const BUILDING_MAX_DIST = 20
const BUILDING_COUNT = 24
const BUILDING_COLOR = 0x0a1525
const BUILDING_ROUGHNESS = 0.65
const BUILDING_METALNESS = 0.35
const BUILDING_WINDOW_COLOR = 0x14556e
const BUILDING_WINDOW_OPACITY = 0.18

const STREET_LIGHT_COLOR = 0x0d3a4d
const STREET_LIGHT_EMISSIVE = 0x0a3342
const STREET_LIGHT_EMISSIVE_INTENSITY = 0.06
const STREET_LIGHT_SPACING = 8
const STREET_LIGHT_HEIGHT = 3.5

const RSU_COLOR = 0x0e2840
const RSU_EMISSIVE = 0x062a38
const RSU_EMISSIVE_INTENSITY = 0.04

const TECH_LINE_COLOR = 0x18c4e6
const TECH_LINE_OPACITY = 0.08

// ============ 接口 ============

interface BuildingDef {
  x: number
  z: number
  w: number
  d: number
  h: number
}

export class EnvironmentBackdropManager {
  private readonly root = new THREE.Group()
  private readonly roadRoot = new THREE.Group()
  private readonly sidewalkRoot = new THREE.Group()
  private readonly buildingRoot = new THREE.Group()
  private readonly roadsideUnitRoot = new THREE.Group()
  private readonly subtleTechLineRoot = new THREE.Group()
  private readonly groundRoot = new THREE.Group()
  private readonly infraRoot = new THREE.Group()

  private vehicleLength = 0
  private floorLevelY = 0

  constructor() {
    this.root.name = 'cityRoadEnvironmentRoot'
    this.roadRoot.name = 'roadRoot'
    this.sidewalkRoot.name = 'sidewalkRoot'
    this.buildingRoot.name = 'buildingRoot'
    this.roadsideUnitRoot.name = 'roadsideUnitRoot'
    this.subtleTechLineRoot.name = 'subtleTechLineRoot'

    this.root.add(this.roadRoot)
    this.root.add(this.sidewalkRoot)
    this.root.add(this.buildingRoot)
    this.root.add(this.roadsideUnitRoot)
    this.root.add(this.subtleTechLineRoot)

    this.groundRoot.name = 'groundRoot'
    this.infraRoot.name = 'infraRoot'
    this.root.add(this.groundRoot)
    this.root.add(this.infraRoot)
  }

  public getRoot(): THREE.Group {
    return this.root
  }

  // ============ 公共 API ============

  /**
   * 根据车辆尺寸与落位重建城市道路测试场。
   * 在 DigitalTwinEngine 车辆落位后调用。
   */
  public calibrateToVehicle(vehicleRoot: THREE.Object3D, floorLevelY: number): void {
    vehicleRoot.updateMatrixWorld(true)
    const box = new THREE.Box3().setFromObject(vehicleRoot)
    const size = box.getSize(new THREE.Vector3())
    const L = Math.max(size.x, size.z)

    this.vehicleLength = L
    this.floorLevelY = floorLevelY

    logger.info(
      'CityRoad',
      `Calibrated: vehicleLength=${L.toFixed(2)}  floorY=${floorLevelY.toFixed(3)}  roadWidth=${ROAD_WIDTH.toFixed(1)}`,
    )

    this.buildRoad(L)
    this.buildSidewalks()
    this.buildBuildings()
    this.buildRoadsideUnits()
    this.buildTechLines()
    this.buildGround()
    this.buildInfraNodes()
  }

  public getVehicleLength(): number {
    return this.vehicleLength
  }

  // ============ 1. 道路 ============

  private buildRoad(L: number): void {
    this.roadRoot.clear()
    const y = this.floorLevelY - 0.01

    // 主路面 — 深蓝黑沥青
    const roadGeom = new THREE.PlaneGeometry(ROAD_WIDTH, ROAD_LENGTH)
    const roadMat = new THREE.MeshPhysicalMaterial({
      color: ROAD_COLOR,
      roughness: ROAD_ROUGHNESS,
      metalness: ROAD_METALNESS,
      depthWrite: true,
    })
    const road = new THREE.Mesh(roadGeom, roadMat)
    road.rotation.x = -Math.PI / 2
    road.position.y = y
    road.name = 'AegisDrive_Road'
    road.receiveShadow = true
    this.roadRoot.add(road)

    // 车道标线 — 中央虚线
    const dashLen = 2.0
    const gapLen = 3.0
    const totalDashLen = dashLen + gapLen
    const halfLen = ROAD_LENGTH / 2
    const markingY = y + 0.003

    for (let z = -halfLen; z < halfLen; z += totalDashLen) {
      const dashGeom = new THREE.PlaneGeometry(MARKING_WIDTH, dashLen)
      const dashMat = new THREE.MeshBasicMaterial({
        color: MARKING_COLOR,
        transparent: true,
        opacity: MARKING_OPACITY,
        depthWrite: false,
      })
      const dash = new THREE.Mesh(dashGeom, dashMat)
      dash.rotation.x = -Math.PI / 2
      dash.position.set(0, markingY, z + dashLen / 2)
      dash.name = 'AegisDrive_CenterDash'
      dash.renderOrder = 1
      this.roadRoot.add(dash)
    }

    // 道路边缘实线（左右各两条）
    const edgeColors = [0x1b6f88, 0x144f64]
    const edgeOffsets = [ROAD_WIDTH / 2 - 0.3, ROAD_WIDTH / 2 - 0.8]
    edgeOffsets.forEach((offset, ei) => {
      ;[-1, 1].forEach((side) => {
        const edgeGeom = new THREE.PlaneGeometry(0.12, ROAD_LENGTH)
        const edgeMat = new THREE.MeshBasicMaterial({
          color: edgeColors[ei],
          transparent: true,
          opacity: 0.2 - ei * 0.05,
          depthWrite: false,
        })
        const edge = new THREE.Mesh(edgeGeom, edgeMat)
        edge.rotation.x = -Math.PI / 2
        edge.position.set(side * offset, markingY, 0)
        edge.name = `AegisDrive_EdgeLine_${ei}_${side > 0 ? 'R' : 'L'}`
        edge.renderOrder = 1
        this.roadRoot.add(edge)
      })
    })

    // 车道分隔虚线（中央两侧各一条）
    const laneOffsets = [2.0, -2.0]
    laneOffsets.forEach((lo) => {
      for (let z = -halfLen; z < halfLen; z += totalDashLen) {
        const dashGeom = new THREE.PlaneGeometry(MARKING_WIDTH * 0.8, dashLen * 0.7)
        const dashMat = new THREE.MeshBasicMaterial({
          color: MARKING_COLOR,
          transparent: true,
          opacity: MARKING_OPACITY * 0.6,
          depthWrite: false,
        })
        const dash = new THREE.Mesh(dashGeom, dashMat)
        dash.rotation.x = -Math.PI / 2
        dash.position.set(lo, markingY, z + dashLen * 0.35)
        dash.name = `AegisDrive_LaneDash_${lo > 0 ? 'R' : 'L'}`
        dash.renderOrder = 1
        this.roadRoot.add(dash)
      }
    })
  }

  // ============ 2. 人行道 ============

  private buildSidewalks(): void {
    this.sidewalkRoot.clear()
    const y = this.floorLevelY + SIDEWALK_ELEVATION

    const swGeom = new THREE.BoxGeometry(SIDEWALK_WIDTH, 0.08, ROAD_LENGTH)
    const swMat = new THREE.MeshPhysicalMaterial({
      color: SIDEWALK_COLOR,
      roughness: SIDEWALK_ROUGHNESS,
      metalness: 0.1,
    })

    ;[-1, 1].forEach((side) => {
      const sw = new THREE.Mesh(swGeom, swMat)
      sw.position.set(side * (ROAD_WIDTH / 2 + SIDEWALK_WIDTH / 2), y, 0)
      sw.name = `AegisDrive_Sidewalk_${side > 0 ? 'R' : 'L'}`
      sw.receiveShadow = true
      sw.castShadow = true
      this.sidewalkRoot.add(sw)
    })
  }

  // ============ 3. 城市建筑（基座+塔楼+屋顶设备+内凹窗户） ============

  private buildBuildings(): void {
    this.buildingRoot.clear()

    const defs = this.generateBuildingLayout()
    const bodyMat = new THREE.MeshPhysicalMaterial({
      color: BUILDING_COLOR,
      roughness: BUILDING_ROUGHNESS,
      metalness: BUILDING_METALNESS,
    })
    // 内凹窗户 — 深色 recess
    const recessMat = new THREE.MeshBasicMaterial({
      color: 0x030810,
      depthWrite: true,
      side: THREE.DoubleSide,
    })
    // 窗框微弱发光
    const frameMat = new THREE.MeshBasicMaterial({
      color: BUILDING_WINDOW_COLOR,
      transparent: true,
      opacity: BUILDING_WINDOW_OPACITY,
      depthWrite: false,
    })

    defs.forEach((def, index) => {
      const group = new THREE.Group()
      group.name = `AegisDrive_Building_${index}`

      // -- 基座段（较宽，模拟商业裙楼/入口层） --
      const baseH = 1.0 + Math.random() * 1.4
      const baseW = def.w + 0.8 + Math.random() * 0.4
      const baseD = def.d + 0.8 + Math.random() * 0.4
      const base = new THREE.Mesh(new THREE.BoxGeometry(baseW, baseH, baseD), bodyMat)
      base.position.y = baseH / 2
      base.castShadow = true
      base.receiveShadow = true
      group.add(base)

      // -- 塔楼段（收窄） --
      const towerH = def.h - baseH
      const towerW = Math.max(1.4, def.w - 1.0 - Math.random() * 0.8)
      const towerD = Math.max(1.2, def.d - 1.2 - Math.random() * 0.8)
      const tower = new THREE.Mesh(new THREE.BoxGeometry(towerW, towerH, towerD), bodyMat)
      tower.position.y = baseH + towerH / 2
      tower.castShadow = true
      tower.receiveShadow = true
      group.add(tower)

      // -- 屋顶设备 --
      const topY = baseH + towerH
      this.addRoofEquipment(group, towerW, towerD, topY)

      // -- 内凹窗户阵列（仅面向道路一侧立面） --
      const isRight = def.x > 0
      const facadeLocalX = isRight ? -def.w / 2 : def.w / 2
      const cols = Math.max(3, Math.floor(def.w / 1.0))
      const rows = Math.max(3, Math.floor(def.h / 0.95))
      const winW = (def.w - 0.35) / cols
      const winH = (def.h - 0.5) / rows

      // 单窗 recess 几何复用
      const innerGeom = new THREE.PlaneGeometry(winW * 0.5, winH * 0.48)
      const frameGeom = new THREE.PlaneGeometry(winW * 0.58, winH * 0.56)

      for (let r = 0; r < rows; r++) {
        for (let c = 0; c < cols; c++) {
          const wy = 0.35 + r * winH + winH / 2
          const wz = -def.d / 2 + 0.3 + c * winW + winW / 2
          const recessX = facadeLocalX + (isRight ? 0.012 : -0.012)

          // 内凹深色面
          const recess = new THREE.Mesh(innerGeom, recessMat)
          recess.position.set(recessX, wy, wz)
          recess.rotation.y = isRight ? -Math.PI / 2 : Math.PI / 2
          recess.renderOrder = 1
          group.add(recess)

          // 窗框微光
          const frame = new THREE.Mesh(frameGeom, frameMat)
          frame.position.set(facadeLocalX + (isRight ? 0.005 : -0.005), wy, wz)
          frame.rotation.y = isRight ? -Math.PI / 2 : Math.PI / 2
          frame.renderOrder = 2
          group.add(frame)
        }
      }

      group.position.set(def.x, this.floorLevelY, def.z)
      this.buildingRoot.add(group)
    })

    logger.debug('CityRoad', `Generated ${defs.length} detailed buildings`)
  }

  /** 在建筑顶部添加小型设备（空调外机/电梯井/通风管） */
  private addRoofEquipment(parent: THREE.Group, tw: number, td: number, topY: number): void {
    const eqMat = new THREE.MeshPhysicalMaterial({
      color: 0x070e1a,
      roughness: 0.55,
      metalness: 0.5,
    })

    // 1-2 个方形设备
    const count = 1 + Math.floor(Math.random() * 2)
    for (let i = 0; i < count; i++) {
      const bw = 0.3 + Math.random() * 0.5
      const bd = 0.25 + Math.random() * 0.4
      const bh = 0.35 + Math.random() * 0.55
      const box = new THREE.Mesh(new THREE.BoxGeometry(bw, bh, bd), eqMat)
      box.position.set(
        (Math.random() - 0.5) * tw * 0.5,
        topY + bh / 2,
        (Math.random() - 0.5) * td * 0.5,
      )
      box.castShadow = true
      parent.add(box)
    }

    // 偶尔加一个圆柱通风管
    if (Math.random() > 0.45) {
      const cr = 0.12 + Math.random() * 0.15
      const ch = 0.4 + Math.random() * 0.5
      const cyl = new THREE.Mesh(new THREE.CylinderGeometry(cr, cr, ch, 8), eqMat)
      cyl.position.set(
        (Math.random() - 0.5) * tw * 0.35,
        topY + ch / 2,
        (Math.random() - 0.5) * td * 0.35,
      )
      cyl.castShadow = true
      parent.add(cyl)
    }
  }

  private generateBuildingLayout(): BuildingDef[] {
    const defs: BuildingDef[] = []
    const halfRoad = ROAD_WIDTH / 2 + SIDEWALK_WIDTH + 0.5
    const halfLen = ROAD_LENGTH / 2 - 2

    const heightPool = [
      5.5, 6.5, 8.0, 7.0, 9.5, 6.0, 5.0, 10.0, 7.5, 8.5, 6.5, 9.0,
      5.5, 7.0, 8.0, 10.5, 6.0, 9.5, 7.5, 5.0, 8.5, 6.5, 11.0, 7.0,
    ]
    const distPool = [
      9.5, 12.0, 14.5, 16.0, 18.5, 10.5, 13.0, 15.5, 17.5, 19.5, 11.0, 14.0,
      10.0, 12.5, 15.0, 17.0, 19.0, 11.5, 13.5, 16.5, 18.0, 10.5, 14.5, 12.0,
    ]

    for (let i = 0; i < BUILDING_COUNT; i++) {
      const side = i % 2 === 0 ? -1 : 1
      const z = -halfLen + (i / BUILDING_COUNT) * (halfLen * 2) + (Math.random() - 0.5) * 4
      const dist = distPool[i % distPool.length]
      const x = side * (halfRoad + dist)
      const w = 2.2 + Math.random() * 3.8
      const d = 1.8 + Math.random() * 3.0
      const h = heightPool[i % heightPool.length]

      defs.push({ x, z, w, d, h })
    }

    return defs
  }

  // ============ 4. 路侧设备 ============

  private buildRoadsideUnits(): void {
    this.roadsideUnitRoot.clear()

    const sidewalkOuter = ROAD_WIDTH / 2 + SIDEWALK_WIDTH / 2
    const halfLen = ROAD_LENGTH / 2 - 2

    // RSU / roadside compute beacons only. Tall poles are intentionally omitted for clean demo framing.
    for (let z = -halfLen + 6; z <= halfLen - 6; z += 12) {
      ;[-1, 1].forEach((side) => {
        const x = side * (sidewalkOuter + 0.45)
        const rsu = this.createRSU()
        rsu.position.set(x, this.floorLevelY, z)
        this.roadsideUnitRoot.add(rsu)
      })
    }
  }

  private createStreetLight(): THREE.Group {
    const g = new THREE.Group()
    g.name = 'AegisDrive_StreetLight'

    // 灯杆
    const poleGeom = new THREE.CylinderGeometry(0.06, 0.08, STREET_LIGHT_HEIGHT, 8)
    const poleMat = new THREE.MeshPhysicalMaterial({
      color: STREET_LIGHT_COLOR,
      roughness: 0.5,
      metalness: 0.6,
    })
    const pole = new THREE.Mesh(poleGeom, poleMat)
    pole.position.y = STREET_LIGHT_HEIGHT / 2
    pole.castShadow = true
    g.add(pole)

    // 灯臂
    const armGeom = new THREE.BoxGeometry(1.2, 0.06, 0.06)
    const arm = new THREE.Mesh(armGeom, poleMat)
    arm.position.set(0.55, STREET_LIGHT_HEIGHT - 0.15, 0)
    g.add(arm)

    // 灯罩
    const lampGeom = new THREE.CylinderGeometry(0.16, 0.22, 0.25, 12)
    const lampMat = new THREE.MeshStandardMaterial({
      color: STREET_LIGHT_EMISSIVE,
      emissive: STREET_LIGHT_EMISSIVE,
      emissiveIntensity: STREET_LIGHT_EMISSIVE_INTENSITY,
      roughness: 0.3,
      metalness: 0.4,
    })
    const lamp = new THREE.Mesh(lampGeom, lampMat)
    lamp.position.set(1.1, STREET_LIGHT_HEIGHT - 0.2, 0)
    g.add(lamp)

    return g
  }

  private createRSU(): THREE.Group {
    const g = new THREE.Group()
    g.name = 'AegisDrive_LowProfile_RSU'

    const baseMat = new THREE.MeshPhysicalMaterial({
      color: RSU_COLOR,
      emissive: RSU_EMISSIVE,
      emissiveIntensity: RSU_EMISSIVE_INTENSITY * 0.55,
      roughness: 0.34,
      metalness: 0.6,
    })

    const base = new THREE.Mesh(new THREE.CylinderGeometry(0.34, 0.42, 0.16, 24), baseMat)
    base.position.y = 0.08
    g.add(base)

    const core = new THREE.Mesh(new THREE.CylinderGeometry(0.2, 0.24, 0.34, 18), baseMat)
    core.position.y = 0.34
    g.add(core)

    const glow = new THREE.Mesh(
      new THREE.SphereGeometry(0.16, 18, 18),
      new THREE.MeshBasicMaterial({
        color: RSU_EMISSIVE,
        transparent: true,
        opacity: 0.56,
        depthWrite: false
      })
    )
    glow.position.y = 0.6
    g.add(glow)

    const ring = new THREE.Mesh(
      new THREE.RingGeometry(0.38, 0.52, 36),
      new THREE.MeshBasicMaterial({
        color: RSU_EMISSIVE,
        transparent: true,
        opacity: 0.18,
        side: THREE.DoubleSide,
        depthWrite: false
      })
    )
    ring.rotation.x = -Math.PI / 2
    ring.position.y = 0.03
    g.add(ring)

    return g
  }

  private createTrafficSignal(): THREE.Group {
    const g = new THREE.Group()
    g.name = 'AegisDrive_TrafficSignal'

    // 杆
    const poleGeom = new THREE.CylinderGeometry(0.06, 0.08, 2.8, 8)
    const poleMat = new THREE.MeshPhysicalMaterial({
      color: 0x0d2838,
      roughness: 0.5,
      metalness: 0.55,
    })
    const pole = new THREE.Mesh(poleGeom, poleMat)
    pole.position.y = 1.4
    g.add(pole)

    // 横臂
    const armGeom = new THREE.BoxGeometry(0.9, 0.05, 0.08)
    const arm = new THREE.Mesh(armGeom, poleMat)
    arm.position.set(0.4, 2.7, 0)
    g.add(arm)

    // 信号灯主体
    const sigBoxGeom = new THREE.BoxGeometry(0.18, 0.45, 0.12)
    const sigMat = new THREE.MeshStandardMaterial({
      color: 0x081a26,
      roughness: 0.3,
      metalness: 0.5,
    })
    const sigBox = new THREE.Mesh(sigBoxGeom, sigMat)
    sigBox.position.set(0.8, 2.55, 0)
    g.add(sigBox)

    // 红黄绿三色灯点
    const colors = [0x22ff44, 0xffcc00, 0xff2233]
    const names = ['green', 'yellow', 'red']
    colors.forEach((c, i) => {
      const bulb = new THREE.Mesh(
        new THREE.SphereGeometry(0.04, 10, 10),
        new THREE.MeshBasicMaterial({ color: c })
      )
      bulb.name = `signal_${names[i]}`
      bulb.position.set(0.86, 2.68 - i * 0.13, 0.07)
      g.add(bulb)
    })

    return g
  }

  // ============ 5. 科技线 ============

  private buildTechLines(): void {
    this.subtleTechLineRoot.clear()

    const y = this.floorLevelY + 0.004
    const techLineColor = new THREE.Color(TECH_LINE_COLOR)

    // 道路两侧低亮度青蓝细线
    const halfRoad = ROAD_WIDTH / 2 + SIDEWALK_WIDTH + 0.15
    ;[-1, 1].forEach((side) => {
      const points: THREE.Vector3[] = []
      for (let z = -ROAD_LENGTH / 2; z <= ROAD_LENGTH / 2; z += 2) {
        points.push(new THREE.Vector3(side * halfRoad, y, z))
      }
      const geom = new THREE.BufferGeometry().setFromPoints(points)
      const mat = new THREE.LineBasicMaterial({
        color: techLineColor,
        transparent: true,
        opacity: TECH_LINE_OPACITY,
        depthWrite: false,
      })
      const line = new THREE.Line(geom, mat)
      line.name = `AegisDrive_TechEdge_${side > 0 ? 'R' : 'L'}`
      line.renderOrder = 2
      this.subtleTechLineRoot.add(line)
    })

    // 人行道内侧微弱导引线
    const midOffset = ROAD_WIDTH / 2 + 0.1
    ;[-1, 1].forEach((side) => {
      const points: THREE.Vector3[] = []
      for (let z = -ROAD_LENGTH / 2; z <= ROAD_LENGTH / 2; z += 4) {
        points.push(new THREE.Vector3(side * midOffset, y, z))
      }
      const geom = new THREE.BufferGeometry().setFromPoints(points)
      const mat = new THREE.LineBasicMaterial({
        color: techLineColor,
        transparent: true,
        opacity: TECH_LINE_OPACITY * 0.6,
        depthWrite: false,
      })
      const line = new THREE.Line(geom, mat)
      line.name = `AegisDrive_GuideLine_${side > 0 ? 'R' : 'L'}`
      line.renderOrder = 2
      this.subtleTechLineRoot.add(line)
    })
  }

  // ============ 6. 城市地面层 ============

  private buildGround(): void {
    this.groundRoot.clear()

    const y = this.floorLevelY - 0.02
    const groundWidth = 35
    const groundDepth = ROAD_LENGTH + 4
    const sidewalkOuter = ROAD_WIDTH / 2 + SIDEWALK_WIDTH

    const groundGeom = new THREE.PlaneGeometry(groundWidth, groundDepth)
    const groundMat = new THREE.MeshPhysicalMaterial({
      color: 0x060c16,
      roughness: 0.85,
      metalness: 0.08,
      depthWrite: true,
    })

    ;[-1, 1].forEach((side) => {
      const ground = new THREE.Mesh(groundGeom, groundMat)
      ground.rotation.x = -Math.PI / 2
      ground.position.set(side * (sidewalkOuter + groundWidth / 2), y, 0)
      ground.name = `AegisDrive_Ground_${side > 0 ? 'R' : 'L'}`
      ground.receiveShadow = true
      this.groundRoot.add(ground)
    })
  }

  // ============ 7. 项目架构可视化 ============

  private buildInfraNodes(): void {
    this.infraRoot.clear()

    const sidewalkOuter = ROAD_WIDTH / 2 + SIDEWALK_WIDTH
    const halfLen = ROAD_LENGTH / 2
    const farDist = BUILDING_MAX_DIST + 4

    // 深蓝灰金属材质（复用）
    const infraBodyMat = new THREE.MeshPhysicalMaterial({
      color: 0x0a1828,
      roughness: 0.5,
      metalness: 0.5,
    })
    const indicatorMat = new THREE.MeshBasicMaterial({
      color: 0x00b8d4,
      transparent: true,
      opacity: 0.7,
    })

    // --- OTA 云服务塔 (4~6 个) ---
    const towerCount = 5
    for (let i = 0; i < towerCount; i++) {
      const side = i % 2 === 0 ? -1 : 1
      const z = -halfLen * 0.8 + (i / (towerCount - 1)) * halfLen * 1.6
      const x = side * (sidewalkOuter + farDist + Math.random() * 3)
      const group = new THREE.Group()
      group.name = `AegisDrive_OTATower_${i}`

      const segCount = 2 + Math.floor(Math.random() * 2) // 2-3 段
      let cumY = 0
      let segW = 0.7
      for (let s = 0; s < segCount; s++) {
        const segH = 0.9 + Math.random() * 0.4
        const seg = new THREE.Mesh(new THREE.BoxGeometry(segW, segH, segW), infraBodyMat)
        seg.position.y = cumY + segH / 2
        seg.castShadow = true
        group.add(seg)

        // 指示灯点在每段顶部边缘
        const dot = new THREE.Mesh(new THREE.SphereGeometry(0.04, 6, 6), indicatorMat)
        dot.position.set(segW / 2 + 0.02, cumY + segH - 0.08, 0)
        group.add(dot)

        cumY += segH
        segW = Math.max(0.35, segW - 0.15)
      }

      // 天线
      const antGeom = new THREE.CylinderGeometry(0.02, 0.02, 0.5, 6)
      const ant = new THREE.Mesh(antGeom, infraBodyMat)
      ant.position.y = cumY + 0.25
      group.add(ant)

      group.position.set(x, this.floorLevelY, z)
      this.infraRoot.add(group)
    }

    // --- 区块链节点环 (4 个) ---
    const cornerDist = halfLen * 0.85
    const cornerX = sidewalkOuter + farDist + 2
    const cornerPositions: [number, number][] = [
      [-cornerX, -cornerDist], [cornerX, -cornerDist],
      [-cornerX, cornerDist], [cornerX, cornerDist],
    ]
    cornerPositions.forEach(([cx, cz], ci) => {
      const group = new THREE.Group()
      group.name = `AegisDrive_BlockchainNode_${ci}`

      // 环
      const ringGeom = new THREE.TorusGeometry(0.6, 0.04, 8, 16)
      const ringMat = new THREE.MeshBasicMaterial({
        color: 0x18c4e6,
        transparent: true,
        opacity: 0.25,
        depthWrite: false,
      })
      const ring = new THREE.Mesh(ringGeom, ringMat)
      ring.rotation.x = Math.PI / 2
      ring.renderOrder = 3
      group.add(ring)

      // 环上的节点球
      const nodeCount = 4
      for (let n = 0; n < nodeCount; n++) {
        const angle = (n / nodeCount) * Math.PI * 2
        const nodeGeom = new THREE.SphereGeometry(0.06, 6, 6)
        const node = new THREE.Mesh(nodeGeom, indicatorMat.clone())
        node.position.set(Math.cos(angle) * 0.6, 0, Math.sin(angle) * 0.6)
        group.add(node)
      }

      // 中心圆柱
      const centerGeom = new THREE.CylinderGeometry(0.1, 0.1, 0.2, 8)
      const center = new THREE.Mesh(centerGeom, infraBodyMat)
      group.add(center)

      group.position.set(cx, this.floorLevelY + 1.2, cz)
      this.infraRoot.add(group)
    })

    // --- 网关中枢 (道路两端各 1 个) ---
    ;[-1, 1].forEach((side) => {
      const z = side * (halfLen - 4)
      const group = new THREE.Group()
      group.name = `AegisDrive_GatewayHub_${side > 0 ? 'Front' : 'Back'}`

      // 底座
      const baseGeom = new THREE.CylinderGeometry(0.4, 0.45, 0.3, 12)
      const base = new THREE.Mesh(baseGeom, infraBodyMat)
      base.position.y = 0.15
      base.castShadow = true
      group.add(base)

      // 上层
      const upperGeom = new THREE.CylinderGeometry(0.25, 0.3, 0.8, 10)
      const upper = new THREE.Mesh(upperGeom, infraBodyMat)
      upper.position.y = 0.55
      upper.castShadow = true
      group.add(upper)

      // 顶部光环
      const topRingGeom = new THREE.TorusGeometry(0.28, 0.03, 6, 12)
      const topRingMat = new THREE.MeshBasicMaterial({
        color: 0x18c4e6,
        transparent: true,
        opacity: 0.25,
        depthWrite: false,
      })
      const topRing = new THREE.Mesh(topRingGeom, topRingMat)
      topRing.rotation.x = Math.PI / 2
      topRing.position.y = 0.95
      topRing.renderOrder = 3
      group.add(topRing)

      // 连接臂 (3 条)
      for (let a = 0; a < 3; a++) {
        const angle = (a / 3) * Math.PI * 2
        const armGeom = new THREE.BoxGeometry(0.08, 0.04, 0.5)
        const arm = new THREE.Mesh(armGeom, infraBodyMat)
        arm.position.set(Math.cos(angle) * 0.35, 0.45, Math.sin(angle) * 0.35)
        arm.rotation.y = angle
        arm.castShadow = true
        group.add(arm)
      }

      group.position.set(0, this.floorLevelY, z)
      this.infraRoot.add(group)
    })

    // --- 边缘计算盒 (附加到部分路灯和 RSU) ---
    const edgeBoxMat = new THREE.MeshPhysicalMaterial({
      color: 0x0c1a30,
      roughness: 0.4,
      metalness: 0.55,
    })
    const edgeIndicatorMat = new THREE.MeshBasicMaterial({
      color: 0x00e5ff,
      transparent: true,
      opacity: 0.6,
    })

    this.roadsideUnitRoot.children.forEach((child, ci) => {
      // 随机选取 ~60% 的路侧设备附加计算盒
      if (Math.random() > 0.6) return

      const boxGeom = new THREE.BoxGeometry(0.2, 0.15, 0.25)
      const box = new THREE.Mesh(boxGeom, edgeBoxMat)
      box.position.set(0.15, 0.35, 0)
      box.castShadow = true
      child.add(box)

      const dot = new THREE.Mesh(new THREE.SphereGeometry(0.025, 5, 5), edgeIndicatorMat)
      dot.position.set(0.15, 0.46, 0)
      child.add(dot)
    })
  }

  // ============ 资源释放 ============

  public dispose(): void {
    this.root.traverse((obj) => {
      if (obj instanceof THREE.Mesh) {
        obj.geometry?.dispose()
        const materials = Array.isArray(obj.material) ? obj.material : [obj.material]
        materials.forEach((m) => m.dispose())
      }
      if (obj instanceof THREE.Line || obj instanceof THREE.LineSegments) {
        obj.geometry?.dispose()
        const materials = Array.isArray(obj.material) ? obj.material : [obj.material]
        materials.forEach((m) => m.dispose())
      }
    })
    this.root.clear()
  }
}
