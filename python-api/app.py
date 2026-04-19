from datetime import datetime, timezone
import os

import psycopg2
from fastapi import FastAPI, HTTPException
from pydantic import BaseModel

from prometheus_client import Counter, generate_latest, CONTENT_TYPE_LATEST
from fastapi.responses import Response

app = FastAPI(title="python-api")

# =========================
# METRICS (PREFIXLİ)
# =========================
python_requests_total = Counter(
    "python_requests_total",
    "Total request count for Python API"
)

python_login_success_total = Counter(
    "python_login_success_total",
    "Successful login count for Python API"
)

python_login_fail_total = Counter(
    "python_login_fail_total",
    "Failed login count for Python API"
)

# =========================
# MODEL
# =========================
class LoginRequest(BaseModel):
    username: str
    password: str

# =========================
# DB CONNECTION
# =========================
def get_conn():
    return psycopg2.connect(
        host=os.getenv("DB_HOST", "postgres"),
        port=os.getenv("DB_PORT", "5432"),
        dbname=os.getenv("DB_NAME", "appdb"),
        user=os.getenv("DB_USER", "appuser"),
        password=os.getenv("DB_PASSWORD", "apppassword"),
        sslmode=os.getenv("DB_SSLMODE", "disable"),
    )

# =========================
# HEALTHCHECK
# =========================
@app.get("/python_healthcheck")
def python_healthcheck():
    python_requests_total.inc()

    return {
        "service": "python-api",
        "timestamp": datetime.now(timezone.utc).isoformat(),
    }

# =========================
# LOGIN
# =========================
@app.post("/python_login")
def python_login(payload: LoginRequest):
    python_requests_total.inc()

    try:
        with get_conn() as conn:
            with conn.cursor() as cur:
                cur.execute(
                    """
                    SELECT EXISTS(
                        SELECT 1
                        FROM users
                        WHERE username = %s AND password = %s
                    )
                    """,
                    (payload.username, payload.password),
                )
                exists = cur.fetchone()[0]

    except Exception:
        python_login_fail_total.inc()
        raise HTTPException(status_code=500, detail="database error")

    if not exists:
        python_login_fail_total.inc()
        raise HTTPException(status_code=401, detail="unauthorized")

    python_login_success_total.inc()

    return {
        "authenticated": True,
        "username": payload.username
    }

# =========================
# METRICS ENDPOINT
# =========================
@app.get("/python_metrics")
def python_metrics():
    return Response(
        content=generate_latest(),
        media_type=CONTENT_TYPE_LATEST
    )