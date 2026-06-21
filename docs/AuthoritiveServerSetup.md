Below is a **production-grade PowerDNS Authoritative setup** using:

* 2 DNS servers (ns1, ns2)
* 1 remote database (PostgreSQL recommended)
* API hosted on **ns1 (recommended)**
* Domain: **mydns.cloud**
* Nameservers:

  * ns1.mydns.cloud
  * ns2.mydns.cloud

---

# 🧠 Architecture Overview

You will run:

### 🖥 DNS Nodes (Authoritative)

* ns1.mydns.cloud → PowerDNS Authoritative + API
* ns2.mydns.cloud → PowerDNS Authoritative only

### 🗄 Database (Remote)

* PostgreSQL (recommended) or MySQL
* Stores zones + records centrally

### 🔌 API Layer

* PowerDNS REST API (built-in)
* Exposed only on ns1

---

# 📦 Recommended Resource Sizing (Production)

## 🖥 ns1 (DNS + API)

* CPU: 2–4 vCPU
* RAM: 4–8 GB
* Disk: 20–40 GB SSD
* Network: 1 Gbps recommended

> Handles API + DNS queries

---

## 🖥 ns2 (DNS only)

* CPU: 2 vCPU
* RAM: 2–4 GB
* Disk: 20 GB SSD
* Network: 1 Gbps recommended

> Pure redundant authoritative DNS node

---

## 🗄 DB Server (PostgreSQL)

* CPU: 2–4 vCPU
* RAM: 4–8 GB
* Disk: 50+ GB SSD (depends on zones)
* IOPS matters more than size

---

# 🔐 Ports Required

| Service       | Port           |
| ------------- | -------------- |
| DNS (UDP/TCP) | 53             |
| PowerDNS API  | 8081 (or 8080) |
| PostgreSQL    | 5432           |

---

# 🗄 Database Setup (PostgreSQL)

Install schema:

```sql
CREATE DATABASE pdns;

CREATE USER pdns WITH PASSWORD 'strongpassword';
GRANT ALL PRIVILEGES ON DATABASE pdns TO pdns;
```

Then import PowerDNS schema:

```bash
psql -U pdns -d pdns -f /usr/share/doc/pdns/schema.pgsql.sql
```

---

# ⚙️ ns1 Configuration (PowerDNS + API)

📁 `/etc/powerdns/pdns.conf`

```ini
launch=gpgsql

# DB
gpgsql-host=DB_IP
gpgsql-user=pdns
gpgsql-password=strongpassword
gpgsql-dbname=pdns

# DNS
local-address=0.0.0.0
local-port=53

# API (IMPORTANT)
api=yes
api-key=supersecretkey
webserver=yes
webserver-address=0.0.0.0
webserver-port=8081

# Security
default-soa-mail=hostmaster.mydns.cloud
default-ttl=3600

# Performance
max-cache-entries=1000000
cache-ttl=20
```

---

# ⚙️ ns2 Configuration (Slave-like Authoritative)

Same DB connection:

📁 `/etc/powerdns/pdns.conf`

```ini
launch=gpgsql

gpgsql-host=DB_IP
gpgsql-user=pdns
gpgsql-password=strongpassword
gpgsql-dbname=pdns

local-address=0.0.0.0
local-port=53

# NO API on ns2 (recommended)
api=no
webserver=no

default-ttl=3600
```

---

# 🌐 DNS Records Setup (Required Bootstrap)

You must register glue records at your registrar:

### Nameservers:

```
ns1.mydns.cloud → YOUR_NS1_IP
ns2.mydns.cloud → YOUR_NS2_IP
```

### Then create zone:

```bash
pdnsutil create-zone mydns.cloud ns1.mydns.cloud
pdnsutil add-record mydns.cloud ns2 A YOUR_NS2_IP
pdnsutil add-record mydns.cloud ns1 A YOUR_NS1_IP
```

---

# 📡 Required SOA + NS Records

Inside PowerDNS DB:

### NS records

```
mydns.cloud → ns1.mydns.cloud
mydns.cloud → ns2.mydns.cloud
```

### SOA example

```
ns1.mydns.cloud hostmaster.mydns.cloud 2026062101 7200 3600 1209600 3600
```

---

# 🔥 Firewall Rules

## ns1 / ns2

```bash
ufw allow 53
ufw allow 53/udp
ufw allow 53/tcp
```

## ns1 only

```bash
ufw allow 8081/tcp
```

## DB server

```bash
ufw allow from NS1_IP to any port 5432
ufw allow from NS2_IP to any port 5432
```

---

# 🚀 API Hosting Strategy

## Option A (Recommended)

✔ API only on ns1
✔ ns2 is pure DNS node
✔ DB is shared

👉 simpler, safer

---

## PowerDNS API endpoints

Example:

```bash
GET  /api/v1/servers/localhost/zones
POST /api/v1/servers/localhost/zones
```

Header:

```
X-API-Key: supersecretkey
```

---

# ⚡ High Availability Design

```
            Internet
                |
        -----------------
        |               |
   ns1.mydns.cloud  ns2.mydns.cloud
        |               |
        ----- DNS Queries -----
                |
           PostgreSQL DB
```

---

# 🧩 Production Improvements (Strongly Recommended)

### 1. Add keepalived (optional)

* Floating IP for ns1/ns2 management

### 2. Enable query logging only temporarily

* Avoid performance hit

### 3. Use PostgreSQL replication (optional upgrade)

* If DB becomes bottleneck

### 4. Rate limiting (PowerDNS Recursor not needed here)

---

# 🔐 Security Checklist

* Disable API on ns2
* Restrict DB access by IP only
* Use TLS proxy for API if exposed externally
* Rotate API key regularly
* Disable zone transfer unless needed

---

# 🧪 Quick Validation Commands

```bash
dig @ns1.mydns.cloud mydns.cloud
dig @ns2.mydns.cloud mydns.cloud
```

Check API:

```bash
curl -H "X-API-Key: supersecretkey" \
http://ns1.mydns.cloud:8081/api/v1/servers/localhost/zones
```

