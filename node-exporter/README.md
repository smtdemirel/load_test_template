# Node Exporter

Bu servis host machine metriklerini Prometheus'a export eder.

## Default endpoint
http://localhost:9100/metrics

## Sağladığı metrikler
- CPU usage
- Memory usage
- Disk usage
- Network traffic

## Docker kullanımı
Prometheus scrape eder:
node-exporter:9100