/**
 * Warehouse Express 3D - All-in-One Local Runner
 * Zero-dependency: Menjalankan Backend (Port 8080) & Frontend Server (Port 3000)
 * sekaligus membuka game di browser secara otomatis.
 */

const http = require('http');
const fs = require('fs');
const path = require('path');
const { exec } = require('child_process');

const FRONTEND_PORT = process.env.FRONTEND_PORT || 3000;
const FRONTEND_DIR = path.join(__dirname, 'frontend');

const MIME_TYPES = {
  '.html': 'text/html; charset=utf-8',
  '.css': 'text/css; charset=utf-8',
  '.js': 'application/javascript; charset=utf-8',
  '.json': 'application/json; charset=utf-8',
  '.png': 'image/png',
  '.jpg': 'image/jpeg',
  '.jpeg': 'image/jpeg',
  '.gif': 'image/gif',
  '.svg': 'image/svg+xml',
  '.ico': 'image/x-icon',
  '.mp3': 'audio/mpeg',
  '.wav': 'audio/wav',
  '.ogg': 'audio/ogg'
};

// 1. Jalankan Backend Server (Port 8080)
try {
  require('./backend/server.js');
} catch (err) {
  console.error('[Error] Gagal menjalankan backend server:', err.message);
  process.exit(1);
}

// 2. Jalankan Frontend Static Server (Port 3000)
const frontendServer = http.createServer((req, res) => {
  let reqPath = decodeURI(req.url.split('?')[0]);
  if (reqPath === '/' || reqPath === '') {
    reqPath = '/index.html';
  }

  const safePath = path.normalize(path.join(FRONTEND_DIR, reqPath));

  // Cegah directory traversal
  if (!safePath.startsWith(FRONTEND_DIR)) {
    res.writeHead(403, { 'Content-Type': 'text/plain; charset=utf-8' });
    res.end('403 Forbidden');
    return;
  }

  fs.stat(safePath, (err, stats) => {
    if (err || !stats.isFile()) {
      res.writeHead(404, { 'Content-Type': 'text/plain; charset=utf-8' });
      res.end('404 Not Found');
      return;
    }

    const ext = path.extname(safePath).toLowerCase();
    const contentType = MIME_TYPES[ext] || 'application/octet-stream';

    res.writeHead(200, {
      'Content-Type': contentType,
      'Content-Length': stats.size,
      'Cache-Control': 'no-cache'
    });

    const stream = fs.createReadStream(safePath);
    stream.on('error', () => {
      if (!res.headersSent) {
        res.writeHead(500, { 'Content-Type': 'text/plain; charset=utf-8' });
      }
      res.end('500 Internal Server Error');
    });
    stream.pipe(res);
  });
});

frontendServer.on('error', (err) => {
  if (err.code === 'EADDRINUSE') {
    console.error(`\n[Peringatan] Port ${FRONTEND_PORT} sudah digunakan aplikasi lain.`);
    console.error(`Silakan tutup aplikasi di port tersebut atau gunakan port lain.\n`);
  } else {
    console.error('[Error Frontend Server]:', err.message);
  }
});

frontendServer.listen(FRONTEND_PORT, () => {
  const gameUrl = `http://localhost:${FRONTEND_PORT}`;
  console.log('\n=====================================================');
  console.log('       🚚 Warehouse Express 3D: Connected City       ');
  console.log('=====================================================');
  console.log(` -> Backend Server : http://localhost:8080`);
  console.log(` -> Frontend Game  : ${gameUrl}`);
  console.log('=====================================================');
  console.log(' Membuka game di peramban (browser) Anda...');
  console.log(' Tekan Ctrl + C di terminal ini untuk mematikan server.\n');

  // Buka browser secara otomatis
  const startCmd = process.platform === 'win32' ? `start "" "${gameUrl}"` :
                   process.platform === 'darwin' ? `open "${gameUrl}"` : `xdg-open "${gameUrl}"`;
  exec(startCmd, () => {});
});

// Tangani Ctrl+C secara bersih
process.on('SIGINT', () => {
  console.log('\nMematikan server...');
  process.exit(0);
});

