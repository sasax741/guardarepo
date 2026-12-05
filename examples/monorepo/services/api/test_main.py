import unittest

from main import health


class TestHealth(unittest.TestCase):
    def test_health(self):
        self.assertEqual(health()["status"], "ok")


if __name__ == "__main__":
    unittest.main()
