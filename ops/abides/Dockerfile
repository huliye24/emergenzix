FROM public.ecr.aws/docker/library/python:3.7-slim@sha256:b53f496ca43e5af6994f8e316cf03af31050bf7944e0e4a308ad86c001cf028b

ENV PYTHONDONTWRITEBYTECODE=1 \
    PYTHONUNBUFFERED=1

WORKDIR /opt/abides
COPY upstream/ /opt/abides/

RUN python -m pip install --no-cache-dir --upgrade "pip<24.1" \
    && python -m pip install --no-cache-dir -r requirements.txt

ENTRYPOINT ["python", "abides.py"]
CMD ["--config_help", "-c", "sparse_zi_100"]
