import unittest

from stats import last_n


class TestStats(unittest.TestCase):
    def test_last_n(self):
        self.assertEqual(last_n([1, 2, 3, 4, 5], 3), [3, 4, 5])


if __name__ == "__main__":
    unittest.main()
