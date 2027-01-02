FROM python:3.13-slim-bookworm
WORKDIR /app
RUN openssl version
COPY publish.py signed_address.py public_key.txt ./
CMD ["python", "-B", "publish.py"]
