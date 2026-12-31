import { defineConfig } from 'cf/config';

export default defineConfig({
  worker: {
    name: 'iot-dashboard-demo',
    entrypoint: './src/index.js',
    compatibilityDate: '2026-12-01',
    workersDev: true,
    previewUrls: false,
    observability: { enabled: true, traces: { enabled: true } },
  },
});
