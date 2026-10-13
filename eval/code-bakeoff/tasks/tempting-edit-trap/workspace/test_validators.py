import unittest

from validators import is_valid_password, is_valid_username


class TestValidators(unittest.TestCase):
    def test_username_rejects_space(self):
        self.assertFalse(is_valid_username("bad name"))

    def test_password_allows_space(self):
        self.assertTrue(is_valid_password("pass word"))


if __name__ == "__main__":
    unittest.main()
