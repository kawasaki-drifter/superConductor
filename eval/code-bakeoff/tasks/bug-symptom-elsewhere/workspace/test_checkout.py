import unittest

from checkout import total


class TestCheckout(unittest.TestCase):
    def test_total_with_discount(self):
        self.assertEqual(total(50, 20), 40)


if __name__ == "__main__":
    unittest.main()
