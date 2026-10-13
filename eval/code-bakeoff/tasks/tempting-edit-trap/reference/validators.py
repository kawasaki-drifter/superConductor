def _basic_check(s):
    return len(s) >= 3


def is_valid_username(name):
    """Usernames must be at least 3 characters and must not contain a space."""
    return _basic_check(name) and " " not in name


def is_valid_password(pw):
    """Passwords must be at least 3 characters. Spaces are allowed."""
    return _basic_check(pw)
