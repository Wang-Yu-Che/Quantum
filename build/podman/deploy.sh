#!/usr/bin/env bash
set -euo pipefail

QUADLET_DIR="/etc/containers/systemd"
BASE_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

: "${ALIYUN_REGISTRY:?ALIYUN_REGISTRY is required}"
: "${ALIYUN_NAMESPACE:?ALIYUN_NAMESPACE is required}"
: "${ALIYUN_USERNAME:?ALIYUN_USERNAME is required}"
: "${ALIYUN_PASSWORD:?ALIYUN_PASSWORD is required}"
: "${IMG_TAG:?IMG_TAG is required}"

# 本次部署的服务、镜像以及部署前的旧镜像
declare -a DEPLOYED_SERVICES=()
declare -A NEW_IMAGES=()
declare -A OLD_IMAGES=()

echo "===== Deploy Info ====="
echo "Registry : ${ALIYUN_REGISTRY}"
echo "Namespace: ${ALIYUN_NAMESPACE}"
echo "Tag      : ${IMG_TAG}"
echo

mkdir -p "${QUADLET_DIR}"

echo "===== Login Registry ====="

printf '%s' "${ALIYUN_PASSWORD}" |
  podman login "${ALIYUN_REGISTRY}" \
    -u "${ALIYUN_USERNAME}" \
    --password-stdin

echo
echo "===== Deploy Network ====="

cp "${BASE_DIR}/app.network" \
  "${QUADLET_DIR}/app.network"

deploy_service() {
  local file="$1"
  local type="$2"
  local filename service name image old_image
  local -a substitutions

  filename="$(basename "${file}")"
  service="${filename%.container}"
  name="${service%-${type}}"

  image="${ALIYUN_REGISTRY}/${ALIYUN_NAMESPACE}/${name}-${type}:${IMG_TAG}"

  echo
  echo "Deploying ${service}"
  echo "Image: ${image}"

  # 记录当前容器实际使用的镜像
  old_image="$(
    podman container inspect \
      --format '{{.ImageName}}' \
      "${service}" 2>/dev/null || true
  )"

  DEPLOYED_SERVICES+=("${service}")
  NEW_IMAGES["${service}"]="${image}"
  OLD_IMAGES["${service}"]="${old_image}"

  if [[ -n "${old_image}" ]]; then
    echo "Previous image: ${old_image}"
  fi

  podman pull "${image}"

  substitutions=(-e "s|^Image=.*|Image=${image}|")
  if [[ "${service}" == "hello-api" && -s /etc/quantum/hello-prod.yaml ]]; then
    substitutions+=(-e 's|^# Volume=/etc/quantum/hello-prod.yaml:|Volume=/etc/quantum/hello-prod.yaml:|')
  fi
  sed "${substitutions[@]}" "${file}" > "${QUADLET_DIR}/${filename}"
}

# echo
# echo "===== Prepare RPC ====="

# for file in "${BASE_DIR}"/*-rpc.container; do
#   [[ -f "${file}" ]] || continue
#   deploy_service "${file}" "rpc"
# done

echo
echo "===== Prepare API ====="

for file in "${BASE_DIR}"/*-api.container; do
  [[ -f "${file}" ]] || continue
  deploy_service "${file}" "api"
done

echo
echo "===== Reload systemd ====="

systemctl daemon-reload

# echo
# echo "===== Restart RPC ====="

# for file in "${BASE_DIR}"/*-rpc.container; do
#   [[ -f "${file}" ]] || continue

#   service="$(basename "${file}" .container)"
#   echo "Restarting ${service}"
#   systemctl restart "${service}.service"
# done

echo
echo "===== Restart API ====="

for file in "${BASE_DIR}"/*-api.container; do
  [[ -f "${file}" ]] || continue

  service="$(basename "${file}" .container)"
  echo "Restarting ${service}"
  systemctl restart "${service}.service"
done

# 至少确认新容器启动且使用正确镜像
echo
echo "===== Verify Deployment ====="

for service in "${DEPLOYED_SERVICES[@]}"; do
  systemctl is-active --quiet "${service}.service"

  running="$(
    podman container inspect \
      --format '{{.State.Running}}' "${service}"
  )"

  actual_image="$(
    podman container inspect \
      --format '{{.ImageName}}' "${service}"
  )"

  if [[ "${running}" != "true" ]] ||
     [[ "${actual_image}" != "${NEW_IMAGES[$service]}" ]]; then
    echo "Deployment verification failed: ${service}" >&2
    exit 1
  fi

  echo "Verified: ${service}"
done

# 仅在新旧版本不同、且全部容器验证通过后清理
echo
echo "===== Cleanup Old Images ====="

for service in "${DEPLOYED_SERVICES[@]}"; do
  new_image="${NEW_IMAGES[$service]}"
  old_image="${OLD_IMAGES[$service]}"
  repo="${new_image%:*}"

  # 同版本重复部署时不清理，避免丢失回滚版本
  if [[ "${old_image}" == "${new_image}" ]]; then
    echo "Same version: ${service}, skip cleanup"
    continue
  fi

  # 仅允许保留同一仓库的旧镜像
  if [[ "${old_image}" != "${repo}:"* ]]; then
    old_image=""
  fi

  while IFS='|' read -r image_repo tag; do
    [[ "${image_repo}" == "${repo}" ]] || continue
    [[ "${tag}" == "<none>" ]] && continue

    candidate="${image_repo}:${tag}"

    # 保留当前版本和上一次运行版本
    if [[ "${candidate}" == "${new_image}" ]] ||
       [[ "${candidate}" == "${old_image}" ]]; then
      echo "Keep: ${candidate}"
      continue
    fi

    echo "Remove: ${candidate}"

    # 不使用 --force，避免影响仍被容器引用的镜像
    podman rmi "${candidate}" ||
      echo "Warning: could not remove ${candidate}"

  done < <(
    podman images \
      --format '{{.Repository}}|{{.Tag}}'
  )
done

echo
echo "===== Podman Containers ====="
podman ps

echo
echo "===== Podman Disk Usage ====="
podman system df

echo
echo "===== Deployment Complete ====="
