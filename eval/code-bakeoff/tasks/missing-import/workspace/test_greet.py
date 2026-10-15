import unittest

from greet import shout_count


class TestGreet(unittest.TestCase):
    def test_shout_count(self):
        self.assertEqual(shout_count("hi", 4), "hi hi")


if __name__ == "__main__":
    unittest.main()
