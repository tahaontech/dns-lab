# 📡 dns-lab — PowerDNS Authoritative Server (Local Dev + SaaS Base)

A local DNS lab environment using **PowerDNS Authoritative Server**, PostgreSQL, and API automation for building DNS-as-a-Service platforms.

This project is designed as a **foundation for a Cloudflare-like DNS system**.

---

# 🚀 Features

* PowerDNS Authoritative Server (API enabled)
* PostgreSQL backend storage
* Docker Compose setup (one command start)
* DNS zone + record management via REST API
* Local DNS testing with `dig`
* SaaS-ready architecture (multi-tenant ready)
* Compatible with Go / NestJS / any backend

---

# 🧱 Architecture

```text id="dns_arch_01"
Client / Admin Panel
        ↓
Backend API (Go / NestJS)
        ↓
PowerDNS REST API (8081)
        ↓
PowerDNS Authoritative Server
        ↓
PostgreSQL (DNS storage)
        ↓
DNS Queries (port 53 UDP/TCP)
```

---

# 📦 Project Structure

```text id="dns_struct_01"
dns-lab/
├── docker-compose.yml
├── pdns/
│   └── pdns.conf
├── postgres/
│   └── init.sql
├── scripts/
│   └── test.go (optional)
└── README.md
```

---

# ⚙️ Requirements

* Docker
* Docker Compose
* `dig` (dnsutils)
* Optional: Go (for test script)

---

# 🐳 Run Locally

Start the full stack:

```bash id="dns_run_01"
docker compose up -d
```

Check services:

```bash id="dns_run_02"
docker ps
```

Expected:

* pdns-postgres
* pdns

---

# 🌐 PowerDNS API

Base URL:

```text id="dns_api_01"
http://localhost:8081/api/v1
```

Auth header:

```http id="dns_api_02"
X-API-Key: supersecretkey
```

---

# 🧠 Core Concepts

## 1. Zone

A zone represents a domain:

```text id="dns_zone_01"
example.test.
```

Create zone:

```bash id="dns_zone_02"
curl -X POST http://localhost:8081/api/v1/servers/localhost/zones \
-H "X-API-Key: supersecretkey" \
-H "Content-Type: application/json" \
-d '{
  "name": "example.test.",
  "kind": "Native",
  "nameservers": [
    "ns1.localdns.test.",
    "ns2.localdns.test."
  ]
}'
```

---

## 2. Record Types

Supported core records:

* A
* AAAA
* CNAME
* MX
* TXT
* NS
* SRV
* CAA

---

# 🧾 Add DNS Record

Example A record:

```bash id="dns_rec_01"
curl -X PATCH http://localhost:8081/api/v1/servers/localhost/zones/example.test. \
-H "X-API-Key: supersecretkey" \
-H "Content-Type: application/json" \
-d '{
  "rrsets": [{
    "name": "example.test.",
    "type": "A",
    "ttl": 300,
    "changetype": "REPLACE",
    "records": [{
      "content": "1.2.3.4",
      "disabled": false
    }]
  }]
}'
```

---

# 🔍 Test DNS Resolution

After creating zone + records:

```bash id="dns_test_01"
dig @127.0.0.1 example.test A
```

Expected:

```text id="dns_test_02"
example.test. 300 IN A 1.2.3.4
```

---

# 📡 Nameserver Concept

## What is a nameserver?

Nameservers define **who is authoritative for a domain**.

Example:

```text id="dns_ns_01"
ns1.localdns.test
ns2.localdns.test
```

---

## Important: Delegation

For real-world usage:

### 1. Inside PowerDNS (zone config)

```text id="dns_ns_02"
NS records are stored in zone
```

### 2. At registrar (required for production)

```text id="dns_ns_03"
Domain must point to:
ns1.yourdns.com
ns2.yourdns.com
```

Without this → DNS is not publicly reachable.

---

# 🧪 Local Testing Flow

1. Start stack
2. Create zone
3. Add records
4. Query via dig

---

# 🧠 Go Example (optional)

You can use Go to automate PowerDNS:

```text id="dns_go_01"
go run main.go
```

It can:

* create zones
* add records
* validate DNS

---

# 🏗️ SaaS Architecture (Recommended)

This repo is your **DNS engine layer**.

Do NOT expose PowerDNS directly.

```text id="dns_saas_01"
User
 ↓
Backend API (NestJS / Go)
 ↓
DNS Service Layer
 ↓
PowerDNS API
 ↓
Database + DNS Engine
```

---

# 💡 Database Model (recommended for SaaS)

```sql id="dns_db_01"
domains
- id
- name
- user_id

dns_records
- id
- domain_id
- host
- type
- content
- ttl
```

---

# 🔐 Security Notes

* Keep PowerDNS API internal only
* Protect port `8081`
* Open only DNS ports:

  * 53 UDP
  * 53 TCP
* Use firewall in production

---

# 🚀 Production Roadmap

After this lab:

### Phase 1

* multi-tenant zones
* record validation
* user system

### Phase 2

* DNS analytics
* query logs
* rate limiting

### Phase 3

* DNSSEC
* HA cluster
* geo DNS

---

# 📌 Summary

This project gives you:

* A working DNS authoritative server
* API-driven DNS management
* Local test environment
* Base for DNS SaaS (like Cloudflare DNS)

