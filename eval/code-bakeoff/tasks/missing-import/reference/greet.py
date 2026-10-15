import math


def shout_count(word, n):
    """Return word repeated ceil(n / 2) times, space-separated."""
    times = math.ceil(n / 2)
    return " ".join([word] * times)
