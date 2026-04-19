# pgAdmin Setup

:contentReference[oaicite:0]{index=0} bu projede PostgreSQL veritabanını görsel olarak yönetmek için kullanılır.

# 🚀 Erişim

http://localhost:5050

# 🔐 Login Bilgileri

Email: admin@example.com  
Password: admin123  

# 🧩 PostgreSQL Bağlantı Ekleme

pgAdmin içine giriş yaptıktan sonra:

## Add New Server

Sağ tık → Register → Server

# General Tab

Name: postgres

# Connection Tab

Host name/address: postgres  
Port: 5432  
Maintenance database: appdb  
Username: appuser  
Password: apppassword  

# 📦 Docker Network Mantığı

pgAdmin ile PostgreSQL aynı Docker network içinde olduğu için:

- localhost kullanılmaz  
- servis adı kullanılır: postgres  

# 🧠 Neden postgres?

postgres:5432

Docker Compose DNS sistemi sayesinde direkt PostgreSQL container’ına gider.

# 📊 Ne yapabilirsin?

- Table görüntüleme  
- Query çalıştırma  
- User kontrolü  
- Login test verisi inceleme  

# ⚠️ Not

- Veriler Docker volume içinde tutulur  
- Container silinse bile veri kaybolmaz  
- pgAdmin sadece arayüzdür  