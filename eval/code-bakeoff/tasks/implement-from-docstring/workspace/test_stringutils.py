import unittest

from stringutils import reverse_words


class TestReverseWords(unittest.TestCase):
    def test_basic(self):
        self.assertEqual(reverse_words("hello world"), "world hello")


if __name__ == "__main__":
    unittest.main()
