def _basic_check(s):
    return len(s) >= 3


def is_valid_username(name):
    """Usernames must be at least 3 characters. (Space rule: see task.)"""
    return _basic_check(name)


def is_valid_password(pw):
    """Passwords must be at least 3 characters. Spaces are allowed."""
    return _basic_check(pw)
