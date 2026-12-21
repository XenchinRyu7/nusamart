# Kubernetes Deployment (`deploy/k8s`) — ArgoCD + Kustomize

Folder ini adalah **single source of truth** untuk GitOps (ArgoCD / Rancher Fleet). Semua file yang direferensikan oleh `kustomization.yaml` berada di dalam `deploy/k8s/` sehingga kompatibel dengan default `LoadRestrictionsRootOnly` milik ArgoCD tanpa konfigurasi tambahan.

## 1. Pengaturan ArgoCD Application (untuk tim infra)

Minta tim infra mendaftarkan ArgoCD Application dengan parameter berikut:
- **Repository URL:** URL repo GitLab project ini
- **Target Revision:** `dev`
- **Path:** `deploy/k8s`
- **Destination Namespace:** namespace kamu (mis. `saeful`)
- **Sync Policy:** Automated (`prune: true`, `selfHeal: true`)

## 2. Konfigurasi Database & Secret sebelum sync

1. **Edit `deploy/k8s/00-configmap.yaml`** di branch `dev`:
   - Isi `DB_HOST`, `DB_PORT`, `DB_NAME`, dan `DB_SSLMODE` sesuai PostgreSQL yang dipakai (eksternal atau service `postgres` in-cluster).
2. **Buat Secret `ecommerce-secrets` di Rancher** (Storage → Secrets, di namespace kamu) dengan key:
   - `POSTGRES_USER`
   - `POSTGRES_PASSWORD`
   - `JWT_SECRET` (**wajib minimal 32 karakter** saat `APP_ENV=production`)
   - `INTERNAL_JWT_SECRET` (**wajib minimal 32 karakter**, dibutuhkan saat `internal-iam-service` diaktifkan)

> Jika di namespace kamu sudah ada Secret lama (misal `bookapp-db` dengan key `username`/`password` dan `ecommerce-auth` dengan key `jwt_secret`), kamu bisa langsung ganti `secretKeyRef` di `deploy/k8s/workloads/auth-service.yaml` atau buat Secret baru `ecommerce-secrets` agar semua microservice berbagi satu konvensi yang konsisten.

## 3. Update `deploy-dev` di `.gitlab-ci.yml`

Arahkan `sed` writeback pada stage `deploy-dev` ke folder `deploy/k8s/workloads/`:

```yaml
- sed -i -E "s#^([[:space:]]*image:).*#\\1 ${AUTH_IMAGE}:${IMAGE_TAG}#" deploy/k8s/workloads/auth-service.yaml
- |
  if [ -f frontend/storefront/package.json ]; then
    sed -i -E "s#^([[:space:]]*image:).*#\\1 ${STOREFRONT_IMAGE}:${IMAGE_TAG}#" deploy/k8s/workloads/storefront-ui.yaml
  fi
```

## 4. Menambah service lain secara bertahap

Begitu service lain (mis. `product-catalog-service`, `order-service`, `cart-service`, dll.) sudah punya job build & push di `.gitlab-ci.yml`:
1. Uncomment barisnya di `deploy/k8s/kustomization.yaml`.
2. Tambahkan perintah `sed` untuk file `deploy/k8s/workloads/<service>.yaml` pada job `deploy-dev`.
