# locustfile.py

from locust import HttpUser, task, between
import random


# ---------------------------
# FASTAPI TEST
# ---------------------------
class FastAPIUser(HttpUser):
    host = "http://python-api:8000"
    wait_time = between(1, 2)
    weight = 1

    @task(3)
    def healthcheck(self):
        self.client.get("/python_healthcheck")

    @task(2)
    def login(self):
        n = random.randint(1, 1000)

        username = f"user{n:04d}"
        password = f"pass{n:04d}"

        self.client.post(
            "/python_login",
            json={
                "username": username,
                "password": password
            }
        )


# ---------------------------
# GO TEST
# ---------------------------
class GoUser(HttpUser):
    host = "http://go-api:8081"
    wait_time = between(1, 2)
    weight = 1

    @task(3)
    def healthcheck(self):
        self.client.get("/go_healthcheck")

    @task(2)
    def login(self):
        n = random.randint(1, 1000)

        username = f"user{n:04d}"
        password = f"pass{n:04d}"

        self.client.post(
            "/go_login",
            json={
                "username": username,
                "password": password
            }
        )