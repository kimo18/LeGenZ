FROM python:3.13-slim-bookworm
WORKDIR /app
RUN mkdir /data && chown 65534:65534 /data
COPY accounts.py activation_mail.py activation.html server.py ./
USER 65534:65534
CMD ["python","-Bu","server.py"]
