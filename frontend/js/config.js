/**
 * Warehouse Express 3D - Client Environment & API Configuration
 * Mendeteksi environment secara dinamis untuk deployment produksi, staging, maupun development.
 */

(function () {
  const isLocalhost = Boolean(
    window.location.hostname === 'localhost' ||
    window.location.hostname === '127.0.0.1' ||
    window.location.hostname === '[::1]' ||
    window.location.protocol === 'file:'
  );

  // Jika ada custom runtime injection (misal window.__ENV__.API_BASE_URL)
  const injectedApiUrl = window.__ENV__ && window.__ENV__.API_BASE_URL;

  // Aturan resolusi endpoint API:
  // 1. Injected URL (jika ada)
  // 2. Localhost -> default ke backend port 8080
  // 3. Produksi -> menggunakan relative path '/api' (direkomendasikan via reverse proxy / domain sama)
  let resolvedApiBaseUrl = 'http://localhost:8080';

  if (injectedApiUrl) {
    resolvedApiBaseUrl = injectedApiUrl;
  } else if (!isLocalhost || window.location.port === '3000' || window.location.port === '80' || window.location.port === '') {
    // Gunakan origin yang sama (via Nginx reverse proxy /api/) agar HttpOnly Cookie selalu terkirim
    resolvedApiBaseUrl = window.location.origin;
  }

  window.GAME_CONFIG = {
    ENV: isLocalhost ? 'development' : 'production',
    API_BASE_URL: resolvedApiBaseUrl,
    GOOGLE_CLIENT_ID: (window.__ENV__ && window.__ENV__.GOOGLE_CLIENT_ID) || '',
    ENDPOINTS: {
      HEALTH: `${resolvedApiBaseUrl}/health`,
      AUTH_REGISTER: `${resolvedApiBaseUrl}/api/v1/auth/register`,
      AUTH_LOGIN: `${resolvedApiBaseUrl}/api/v1/auth/login`,
      AUTH_GOOGLE: `${resolvedApiBaseUrl}/api/v1/auth/google`,
      ADMIN_REQUEST_OTP: `${resolvedApiBaseUrl}/api/v1/admin/request-otp`,
      ADMIN_VERIFY_OTP: `${resolvedApiBaseUrl}/api/v1/admin/verify-otp`,
      ADMIN_PLAYERS: `${resolvedApiBaseUrl}/api/v1/admin/players`,
      ADMIN_PLAYER_UPDATE: `${resolvedApiBaseUrl}/api/v1/admin/players/update`,
      ADMIN_PLAYER_DELETE: `${resolvedApiBaseUrl}/api/v1/admin/players/delete`,
      ADMIN_BROADCAST: `${resolvedApiBaseUrl}/api/v1/admin/broadcast`,
      AUTH_REFRESH: `${resolvedApiBaseUrl}/api/v1/auth/refresh`,
      AUTH_LOGOUT: `${resolvedApiBaseUrl}/api/v1/auth/logout`,
      VEHICLES: `${resolvedApiBaseUrl}/api/v1/vehicles`,
      DISPATCH_NEXT: `${resolvedApiBaseUrl}/api/v1/dispatch/next`,
      TELEMETRY_VERIFY: `${resolvedApiBaseUrl}/api/v1/telemetry/verify`,
      PLAYER_SAVE: `${resolvedApiBaseUrl}/api/v1/player/save`,
      PLAYER_LOAD: `${resolvedApiBaseUrl}/api/v1/player/load`,
      LEADERBOARD: `${resolvedApiBaseUrl}/api/v1/leaderboard`
    },
    VERSION: '1.0.0'
  };

  console.log(`[GameConfig] Initialized in ${window.GAME_CONFIG.ENV} mode.`);
  console.log(`[GameConfig] API Base URL: ${window.GAME_CONFIG.API_BASE_URL}`);
})();
