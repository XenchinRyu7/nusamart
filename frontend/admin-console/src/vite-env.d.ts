/// <reference types="vite/client" />

interface ImportMetaEnv {
  readonly VITE_INTERNAL_API_BASE_URL?: string;
  readonly VITE_INTERNAL_API_PREFIX?: string;
  readonly VITE_DEV_INTERNAL_API_TARGET?: string;
}

interface ImportMeta {
  readonly env: ImportMetaEnv;
}
