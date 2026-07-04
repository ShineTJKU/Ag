import { spawn } from 'node:child_process'
import fs from 'node:fs/promises'
import http from 'node:http'
import path from 'node:path'

const chromePath = 'C:\\Program Files\\Google\\Chrome\\Application\\chrome.exe'
const baseUrl = 'http://127.0.0.1:5173'
const screenshotsDir = 'C:\\Users\\29170\\Desktop\\AegisDrive\\AegisDrive_UI_References\\city_road_assets\\screenshots'
const userDataDir = 'C:\\Users\\29170\\Desktop\\AegisDrive\\.tmp-chrome-smoke'

async function sleep(ms) {
  await new Promise((resolve) => setTimeout(resolve, ms))
}

function getJson(url) {
  return new Promise((resolve, reject) => {
    http.get(url, (res) => {
      let body = ''
      res.setEncoding('utf8')
      res.on('data', (chunk) => { body += chunk })
      res.on('end', () => {
        try {
          resolve(JSON.parse(body))
        } catch (error) {
          reject(error)
        }
      })
    }).on('error', reject)
  })
}

async function waitForVersion() {
  const deadline = Date.now() + 10000
  while (Date.now() < deadline) {
    try {
      return await getJson('http://127.0.0.1:9222/json/version')
    } catch {
      await sleep(200)
    }
  }
  throw new Error('Chrome DevTools endpoint was not ready')
}

async function waitForPageTarget() {
  const deadline = Date.now() + 10000
  while (Date.now() < deadline) {
    try {
      const targets = await getJson('http://127.0.0.1:9222/json')
      const page = targets.find((target) => target.type === 'page' && target.webSocketDebuggerUrl)
      if (page) return page
    } catch {
      await sleep(200)
    }
    await sleep(200)
  }
  throw new Error('Chrome page target was not ready')
}

async function connectCdp(wsUrl) {
  const ws = new WebSocket(wsUrl)
  await new Promise((resolve, reject) => {
    ws.addEventListener('open', resolve, { once: true })
    ws.addEventListener('error', reject, { once: true })
  })

  let id = 0
  const pending = new Map()
  const events = []
  ws.addEventListener('message', (event) => {
    const message = JSON.parse(event.data)
    if (message.id && pending.has(message.id)) {
      const { resolve, reject } = pending.get(message.id)
      pending.delete(message.id)
      if (message.error) reject(new Error(message.error.message))
      else resolve(message.result ?? {})
      return
    }
    events.push(message)
  })

  return {
    events,
    send(method, params = {}) {
      const callId = ++id
      ws.send(JSON.stringify({ id: callId, method, params }))
      return new Promise((resolve, reject) => {
        pending.set(callId, { resolve, reject })
      })
    },
    close() {
      ws.close()
    }
  }
}

async function evaluate(client, expression, awaitPromise = true) {
  const result = await client.send('Runtime.evaluate', {
    expression,
    awaitPromise,
    returnByValue: true
  })
  if (result.exceptionDetails) {
    throw new Error(result.exceptionDetails.text || 'Runtime evaluation failed')
  }
  return result.result?.value
}

async function waitFor(client, expression, timeoutMs = 15000) {
  const deadline = Date.now() + timeoutMs
  while (Date.now() < deadline) {
    const value = await evaluate(client, expression)
    if (value) return value
    await sleep(300)
  }
  throw new Error(`Timed out waiting for: ${expression}`)
}

async function screenshot(client, fileName) {
  const { data } = await client.send('Page.captureScreenshot', {
    format: 'png',
    fromSurface: true,
    captureBeyondViewport: false
  })
  const out = path.join(screenshotsDir, fileName)
  await fs.writeFile(out, Buffer.from(data, 'base64'))
  return out
}

await fs.mkdir(screenshotsDir, { recursive: true })
await fs.rm(userDataDir, { recursive: true, force: true })

const chrome = spawn(chromePath, [
  '--headless=new',
  '--remote-debugging-port=9222',
  '--disable-gpu',
  '--no-first-run',
  '--no-default-browser-check',
  `--user-data-dir=${userDataDir}`,
  '--window-size=1600,950',
  'about:blank'
], { stdio: 'ignore' })

try {
  await waitForVersion()
  const pageTarget = await waitForPageTarget()
  const client = await connectCdp(pageTarget.webSocketDebuggerUrl)
  const consoleMessages = []

  await client.send('Page.enable')
  await client.send('Runtime.enable')
  await client.send('Log.enable')
  client.events.push = new Proxy(client.events.push, {
    apply(target, thisArg, args) {
      const message = args[0]
      if (message.method === 'Runtime.consoleAPICalled') {
        consoleMessages.push({
          type: message.params.type,
          text: message.params.args?.map((arg) => arg.value ?? arg.description).join(' ')
        })
      }
      if (message.method === 'Log.entryAdded') {
        consoleMessages.push({
          type: message.params.entry.level,
          text: message.params.entry.text
        })
      }
      return Reflect.apply(target, thisArg, args)
    }
  })

  await client.send('Page.navigate', { url: `${baseUrl}/login` })
  await waitFor(client, 'document.body && document.body.innerText.includes("AegisDrive")')
  await screenshot(client, 'dashboard_smoke_login.png')

  const loginResult = await evaluate(client, `new Promise((resolve) => {
    const inputs = Array.from(document.querySelectorAll('input'));
    inputs[0].value = 'admin';
    inputs[0].dispatchEvent(new Event('input', { bubbles: true }));
    inputs[1].value = 'AegisDrive@123456';
    inputs[1].dispatchEvent(new Event('input', { bubbles: true }));
    const form = document.querySelector('form');
    form.dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));
    setTimeout(() => resolve(JSON.stringify({ href: location.href, text: document.body.innerText.slice(0, 500) })), 3500);
  })`)

  await waitFor(client, 'location.pathname.includes("/dashboard") || document.body.innerText.includes("数字孪生") || document.querySelector("canvas")', 20000)
  await sleep(6000)
  const pageState = await evaluate(client, `(() => {
    const canvas = document.querySelector('canvas');
    return JSON.stringify({
      href: location.href,
      title: document.title,
      body: document.body.innerText.slice(0, 1200),
      canvasCount: document.querySelectorAll('canvas').length,
      canvasSize: canvas ? { width: canvas.width, height: canvas.height, clientWidth: canvas.clientWidth, clientHeight: canvas.clientHeight } : null,
      loginResult: ${loginResult}
    });
  })()`)
  const dashboardShot = await screenshot(client, 'dashboard_complete_city_default.png')

  const buttonClick = await evaluate(client, `(() => {
    const candidates = Array.from(document.querySelectorAll('button'));
    const button = candidates.find((item) => /信任|流程|启动|开始|演示|OTA/i.test(item.innerText));
    if (button) {
      button.click();
      return button.innerText;
    }
    return null;
  })()`)
  await sleep(2500)
  const afterInteraction = await evaluate(client, `(() => {
    return JSON.stringify({
      href: location.href,
      body: document.body.innerText.slice(0, 1200),
      buttonClicked: ${JSON.stringify(buttonClick)}
    });
  })()`)
  const flowShot = await screenshot(client, 'dashboard_complete_city_trust_flow.png')

  client.close()
  const relevantMessages = consoleMessages.filter((item) => ['error', 'warning', 'warn'].includes(item.type))
  console.log(JSON.stringify({
    pageState: JSON.parse(pageState),
    afterInteraction: JSON.parse(afterInteraction),
    screenshots: [dashboardShot, flowShot],
    consoleMessages: relevantMessages.slice(-20)
  }, null, 2))
} finally {
  chrome.kill()
}
