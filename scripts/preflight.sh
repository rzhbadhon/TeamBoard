#!/usr/bin/env sh
# Read-only preflight checks. This script changes nothing.
set -u

PORT="${1:-8080}"
echo "Teamboard preflight (port $PORT)"
echo "--------------------------------"

if [ -r /etc/os-release ]; then
  . /etc/os-release
  echo "OS: ${PRETTY_NAME:-unknown}"
else
  echo "OS: unknown"
fi

if command -v free >/dev/null 2>&1; then
  echo "Memory:"; free -h | sed -n '1,2p'
else
  echo "Memory: 'free' not available"
fi

if command -v df >/dev/null 2>&1; then
  echo "Disk:"; df -h . | sed -n '1,2p'
else
  echo "Disk: 'df' not available"
fi

if command -v ss >/dev/null 2>&1; then
  if ss -ltn | grep -q ":$PORT "; then
    echo "Port $PORT: IN USE (choose another TEAMBOARD_PORT)"
  else
    echo "Port $PORT: free"
  fi
elif command -v netstat >/dev/null 2>&1 && uname -s | grep -Eqi 'linux|darwin'; then
  if netstat -ltn | grep -q ":$PORT "; then
    echo "Port $PORT: IN USE"
  else
    echo "Port $PORT: free"
  fi
else
  echo "Port $PORT: cannot check (no ss/netstat)"
fi

for tool in curl tar; do
  if command -v "$tool" >/dev/null 2>&1; then
    echo "$tool: available"
  else
    echo "$tool: missing (recommended)"
  fi
done

echo "Read-only checks complete; nothing was changed."
