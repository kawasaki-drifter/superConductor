from pricing import apply_discount


def total(price, pct):
    return round(apply_discount(price, pct), 2)
