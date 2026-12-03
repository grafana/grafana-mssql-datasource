#!/bin/sh
set -e

if [ -f /opt/mssql-tools18/bin/sqlcmd ]; then
  sqlcmd="/opt/mssql-tools18/bin/sqlcmd -C"
else
  sqlcmd=/opt/mssql-tools/bin/sqlcmd
fi

$sqlcmd -S 127.0.0.1 -b -U sa -P "$MSSQL_SA_PASSWORD" \
  -Q "IF DB_ID('grafanatest') IS NULL CREATE DATABASE grafanatest; IF SUSER_ID('grafana') IS NULL CREATE LOGIN grafana WITH PASSWORD='Password!', CHECK_POLICY=OFF;"
$sqlcmd -S 127.0.0.1 -b -U sa -P "$MSSQL_SA_PASSWORD" -d grafanatest \
  -Q "IF USER_ID('grafana') IS NULL BEGIN CREATE USER grafana FOR LOGIN grafana; ALTER ROLE db_owner ADD MEMBER grafana; END"
$sqlcmd -S 127.0.0.1 -b -U grafana -P 'Password!' -d grafanatest -Q "SELECT 1"
