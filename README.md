# Docker Auth Demo

Bu proje Go (Gin) ve Python (FastAPI) API’lerinin PostgreSQL ile çalıştığı, Prometheus + Grafana ile izlendiği ve Locust ile load test yapılan bir benchmark ortamıdır.

---

# SERVİSLER

- PostgreSQL 16
- Go API (Gin)
- Python API (FastAPI)
- Prometheus
- Grafana
- Locust

---

# API ENDPOINTLERİ

## GO API (http://localhost:8081)

GET /healthcheck  
Anlık timestamp döner  
Response: {"timestamp":"2026-04-19T20:30:00Z"}

POST /login  
Kullanıcı adı ve şifre kontrol eder  
Request: {"username":"user0001","password":"pass0001"}  
Response (success): {"success":true}  
Response (fail): {"success":false}

---

## PYTHON API (http://localhost:8000)

GET /healthcheck  
Anlık timestamp döner  
Response: {"timestamp":"2026-04-19T20:30:00Z"}

POST /login  
Kullanıcı adı ve şifre kontrol eder  
Request: {"username":"user0001","password":"pass0001"}  
Response (success): {"success":true}  
Response (fail): {"success":false}

---

# POSTGRESQL DEMO KULLANICILAR

user0001 / pass0001  
user0002 / pass0002  
user0003 / pass0003  
user0004 / pass0004  
user0005 / pass0005  
user0006 / pass0006  
user0007 / pass0007  
user0008 / pass0008  
user0009 / pass0009  
user0010 / pass0010  
user0011 / pass0011  
user0012 / pass0012  
user0013 / pass0013  
user0014 / pass0014  
user0015 / pass0015  
user0016 / pass0016  
user0017 / pass0017  
user0018 / pass0018  
user0019 / pass0019  
user0020 / pass0020  
user0021 / pass0021  
user0022 / pass0022  
user0023 / pass0023  
user0024 / pass0024  
user0025 / pass0025  
user0026 / pass0026  
user0027 / pass0027  
user0028 / pass0028  
user0029 / pass0029  
user0030 / pass0030  
user0031 / pass0031  
user0032 / pass0032  
user0033 / pass0033  
user0034 / pass0034  
user0035 / pass0035  
user0036 / pass0036  
user0037 / pass0037  
user0038 / pass0038  
user0039 / pass0039  
user0040 / pass0040  
user0041 / pass0041  
user0042 / pass0042  
user0043 / pass0043  
user0044 / pass0044  
user0045 / pass0045  
user0046 / pass0046  
user0047 / pass0047  
user0048 / pass0048  
user0049 / pass0049  
user0050 / pass0050  
user0051 / pass0051  
user0052 / pass0052  
user0053 / pass0053  
user0054 / pass0054  
user0055 / pass0055  
user0056 / pass0056  
user0057 / pass0057  
user0058 / pass0058  
user0059 / pass0059  
user0060 / pass0060  
user0061 / pass0061  
user0062 / pass0062  
user0063 / pass0063  
user0064 / pass0064  
user0065 / pass0065  
user0066 / pass0066  
user0067 / pass0067  
user0068 / pass0068  
user0069 / pass0069  
user0070 / pass0070  
user0071 / pass0071  
user0072 / pass0072  
user0073 / pass0073  
user0074 / pass0074  
user0075 / pass0075  
user0076 / pass0076  
user0077 / pass0077  
user0078 / pass0078  
user0079 / pass0079  
user0080 / pass0080  
user0081 / pass0081  
user0082 / pass0082  
user0083 / pass0083  
user0084 / pass0084  
user0085 / pass0085  
user0086 / pass0086  
user0087 / pass0087  
user0088 / pass0088  
user0089 / pass0089  
user0090 / pass0090  
user0091 / pass0091  
user0092 / pass0092  
user0093 / pass0093  
user0094 / pass0094  
user0095 / pass0095  
user0096 / pass0096  
user0097 / pass0097  
user0098 / pass0098  
user0099 / pass0099  
user0100 / pass0100  

...

(user0101 - user1000 aynı formatta devam eder)

---

# KURULUM

docker compose up --build

---

# SERVİSLER

Go API: http://localhost:8081  
Python API: http://localhost:8000  
PostgreSQL: localhost:5432  
Prometheus: http://localhost:9090  
Grafana: http://localhost:3000  
Locust: http://localhost:8089  

---

# LOCUST TESTLERİ

Go API: http://go-api:8081  
Python API: http://python-api:8000  

%75 GET /healthcheck  
%25 POST /login  

---

# PROMETHEUS

Go API ve Python API metrics toplar  

---

# GRAFANA

admin / admin123  

---

# KULLANIM SENARYOLARI

Go vs Python performans karşılaştırma  
Login endpoint load test  
PostgreSQL query performansı  
CPU ve RAM kullanımı  
RPS ve latency analizi  

---

# KAPATMA

docker compose down  

---

# VERİ SİLME

docker compose down -v