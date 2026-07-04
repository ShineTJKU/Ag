import { readFile, writeFile } from 'node:fs/promises'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const __filename = fileURLToPath(import.meta.url)
const __dirname = path.dirname(__filename)
const targetPath = path.resolve(__dirname, '../node_modules/three/examples/jsm/capabilities/WebGPU.js')

const patchedContent = `if ( self.GPUShaderStage === undefined ) {

\tself.GPUShaderStage = { VERTEX: 1, FRAGMENT: 2, COMPUTE: 4 };

}

// statics

let staticAdapter = null;
let isAvailable = typeof navigator !== 'undefined' && navigator.gpu !== undefined;

const adapterPromise = typeof window !== 'undefined' && isAvailable
\t? navigator.gpu.requestAdapter().then( ( adapter ) => {

\t\tstaticAdapter = adapter;
\t\tisAvailable = adapter !== null;

\t\treturn adapter;

\t} ).catch( () => {

\t\tstaticAdapter = null;
\t\tisAvailable = false;

\t\treturn null;

\t} )
\t: Promise.resolve( null );

class WebGPU {

\tstatic isAvailable() {

\t\treturn Boolean( isAvailable );

\t}

\tstatic getStaticAdapter() {

\t\treturn staticAdapter;

\t}

\tstatic getAdapterPromise() {

\t\treturn adapterPromise;

\t}

\tstatic getErrorMessage() {

\t\tconst message = 'Your browser does not support <a href="https://gpuweb.github.io/gpuweb/" style="color:blue">WebGPU</a> yet';

\t\tconst element = document.createElement( 'div' );
\t\telement.id = 'webgpumessage';
\t\telement.style.fontFamily = 'monospace';
\t\telement.style.fontSize = '13px';
\t\telement.style.fontWeight = 'normal';
\t\telement.style.textAlign = 'center';
\t\telement.style.background = '#fff';
\t\telement.style.color = '#000';
\t\telement.style.padding = '1.5em';
\t\telement.style.maxWidth = '400px';
\t\telement.style.margin = '5em auto 0';

\t\telement.innerHTML = message;

\t\treturn element;

\t}

}

export default WebGPU;
`

try {
  const current = await readFile(targetPath, 'utf8')
  if (current !== patchedContent) {
    await writeFile(targetPath, patchedContent, 'utf8')
  }
  console.log('[postinstall] patched three WebGPU capability module')
} catch (error) {
  console.warn('[postinstall] failed to patch three WebGPU capability module:', error)
}
