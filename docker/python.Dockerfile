FROM python:3.12-slim
ENV PYTHONUNBUFFERED=1 \
    PYTHONDONTWRITEBYTECODE=1 \
    PIP_NO_CACHE_DIR=1
WORKDIR /svc
# сначала только зависимости: слой пересобирается лишь при смене requirements.txt
COPY requirements.txt ./
RUN pip install -r requirements.txt
COPY run.py ./
COPY app ./app
RUN useradd --uid 10003 --no-create-home py
USER py
EXPOSE 8092
HEALTHCHECK --interval=10s --timeout=3s --start-period=5s --retries=3 \
  CMD ["python", "-c", "import urllib.request as u; u.urlopen('http://127.0.0.1:8092/ping', timeout=2)"]
CMD ["python", "run.py"]
