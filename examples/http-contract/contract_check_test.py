import unittest
from unittest.mock import patch

from jsonschema import ValidationError

from contract_check import check_health


class HealthContractTest(unittest.TestCase):
    def test_accepts_the_service_response(self):
        check_health()

    def test_rejects_a_missing_version(self):
        with patch("service.health", return_value={"status": "ok"}):
            with self.assertRaisesRegex(ValidationError, "'version' is a required property"):
                check_health()


if __name__ == "__main__":
    unittest.main()
