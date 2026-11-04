FROM emergenzix/pytorch-base:c8268a9

LABEL org.opencontainers.image.source="https://github.com/AI4Finance-Foundation/FinRL" \
      org.opencontainers.image.revision="7e98df461cbc7772f16a545a2f13b521e5d0b8f4" \
      org.opencontainers.image.base.digest="sha256:c8268a92a69bd500f8be0e665b2630ee006dadaf7bfbc24249141b15ff622755"

ENV PYTHONDONTWRITEBYTECODE=1 \
    PYTHONUNBUFFERED=1 \
    PYTHONPATH=/opt/finrl

WORKDIR /opt/finrl
COPY upstream/ /opt/finrl/

RUN python -m pip install --no-cache-dir \
        gymnasium==1.2.3 \
        matplotlib==3.9.2 \
        numpy==1.26.4 \
        pandas==2.2.3 \
        sb3-contrib==2.7.1 \
        scikit-learn==1.5.2 \
        stable-baselines3==2.7.1 \
        stockstats==0.6.2 \
        tensorboard==2.18.0

COPY smoke.py /opt/finrl-smoke.py

ENTRYPOINT ["python", "/opt/finrl-smoke.py"]
CMD ["--mode", "info"]
