def reverse_words(s):
    """Reverse the order of whitespace-separated words in s.

    Collapses any run of whitespace between words into a single space, and strips
    leading/trailing whitespace. An empty or all-whitespace input returns "".
    """
    return " ".join(reversed(s.split()))
