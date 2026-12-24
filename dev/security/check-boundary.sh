#!/bin/sh
set -eu
for port in 18000 18001; do
  for path in /internal /internal/ /internal/authentication /internal/users; do
    code=$(curl --noproxy '*' --path-as-is --max-time 10 -sS -o /dev/null -w '%{http_code}' "http://localhost:$port$path")
    if [ "$code" != 403 ]; then
      echo "FAIL: $port$path expected 403, received $code" >&2
      exit 1
    fi
  done
done
curl --noproxy '*' --fail --max-time 10 -sS http://localhost:18000/.well-known/openid-configuration > /dev/null
echo 'PASS: internal paths blocked; OIDC discovery reachable'
