# Kubernetes Deployment — ArgoCD + Root Kustomize

Repository ini memakai [`kustomization.yaml`](../../kustomization.yaml) di **root repo** agar ArgoCD langsung membaca manifest yang sudah ada di file tree (`services/*/k8s/deployment.yaml`, `frontend/*/k8s/deployment.yaml`, dan `deploy/k8s/*.yaml`) tanpa duplikasi file dan tanpa melanggar `LoadRestrictionsRootOnly` milik Kustomize/ArgoCD.

Karena `kustomization.yaml` ada di root, ArgoCD otomatis berjalan dalam mode Kustomize dan mengabaikan file non-K8s di root seperti `docker-compose.yml` dan `.gitlab-ci.yml`.

## 1. Pengaturan ArgoCD Application (untuk tim infra)

Minta tim infra mendaftarkan ArgoCD Application dengan parameter berikut:
- **Repository URL:** URL repo GitLab project ini
- **Target Revision:** `dev`
- **Path:** `.`
- **Destination Namespace:** namespace kamu (mis. `saeful`)
- **Sync Policy:** Automated (`prune: true`, `selfHeal: true`)

## 2. CI Writeback (`deploy-dev` di `.gitlab-ci.yml`)

Tidak perlu mengubah path di `deploy-dev` — tetap langsung update manifest di file tree masing-masing service:

```yaml
- sed -i -E "s#^([[:space:]]*image:).*#\\1 ${AUTH_IMAGE}:${IMAGE_TAG}#" services/auth-service/k8s/deployment.yaml
- |
  if [ -f frontend/storefront/package.json ]; then
    sed -i -E "s#^([[:space:]]*image:).*#\\1 ${STOREFRONT_IMAGE}:${IMAGE_TAG}#" frontend/storefront/k8s/deployment.yaml
  fi
```

## 3. Menambah service lain secara bertahap

Begitu service lain (mis. `product-catalog-service`, `order-service`, `cart-service`, dll.) sudah punya job build & push di `.gitlab-ci.yml`:
1. Uncomment baris `services/<service>/k8s/deployment.yaml` di root `kustomization.yaml`.
2. Tambahkan perintah `sed` untuk file tersebut di job `deploy-dev`.

## 4. Isi folder `deploy/k8s/`

- `03-ingress.yaml` — Gateway-agnostic Ingress yang mengarahkan `/api/v1/*` dan `/internal/v1/*` langsung ke masing-masing Service.
- `01-secrets.yaml` — Referensi template Secret lokal (di cluster/Rancher secret dikelola langsung di namespace, tidak di-apply via ArgoCD).
- `02-postgres.yaml` — Referensi lokal saja (tidak dipakai di `kustomization.yaml` karena cluster memakai PostgreSQL eksternal di luar Kubernetes).
