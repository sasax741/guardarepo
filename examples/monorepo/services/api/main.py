import logging

logger = logging.getLogger(__name__)


def health() -> dict:
    logger.info("health check")
    return {"status": "ok"}
