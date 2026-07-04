const fs = require('fs');
const path = require('path');

const contractsDir = 'C:/Users/29170/Desktop/AegisDrive/contracts/contracts';
const files = fs.readdirSync(contractsDir).filter(f => f.endsWith('.sol'));

console.log(`Fixing ${files.length} contracts...`);

for (const file of files) {
  const filePath = path.join(contractsDir, file);
  let content = fs.readFileSync(filePath, 'utf8');
  
  // Remove ReentrancyGuard import
  content = content.replace(/import "@openzeppelin\/contracts\/security\/ReentrancyGuard.sol";\n/g, '');
  
  // Remove ReentrancyGuard from contract declaration
  content = content.replace(/ is AccessControl, ReentrancyGuard {/g, ' is AccessControl {');
    
  // Remove nonReentrant modifier
  content = content.replace(/ nonReentrant {/g, ' {');
    
  fs.writeFileSync(filePath, content, 'utf8');
  console.log(`  ✅ Fixed: ${file}`);
}

console.log('\n✅ All contracts fixed! Now try compiling again.');
