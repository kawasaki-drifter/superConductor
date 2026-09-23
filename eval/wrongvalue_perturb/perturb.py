"""The widened wrong-value negative generator (24RETR-P22, D-22 Part A).

Frozen call surface: gates/wrongvalue-perturb/CONTRACT.md. Builder-lane implementation against
a reviewer-authored, pre-frozen gate -- see that CONTRACT for the property this module must hold.
Does not touch, import, or replace the six frozen perturb() copies under ops/*-evidence/.
"""
import re

_SECTION_RE = re.compile(r'\bsection (\d+)', re.I)
_YEAR_RE = re.compile(r'\b(19|20)\d{2}\b')
_COUNT_RE = re.compile(r'\b(\d{2,3})\b')

_ACRONYM_RE = re.compile(r'\b[A-Z]{2,}\b')
_TITLECASE_SPAN_RE = re.compile(r'\b(?:[A-Z][a-z]+\s+){1,}[A-Z][a-z]+\b')

_ACRONYM_DECOYS = {
    'NCSC': 'GCHQ',
    'GCHQ': 'NCSC',
    'MI5': 'MI6',
    'MI6': 'MI5',
    'ISC': 'JIC',
    'JIC': 'ISC',
}
_DEFAULT_ACRONYM_DECOY = 'XYZ'

_TITLECASE_DECOYS = {
    'National Cyber Security Centre': 'Government Communications Headquarters',
}
_DEFAULT_TITLECASE_DECOY = 'The Relevant Authority'


def _find_numeric_target(claim):
    """Same three sub-patterns and priority order as the frozen perturb() (section, year, bare
    count) -- see ops/24RETR-P21-evidence/build_spotcheck_sample.py:49-62 (read-only reference)."""
    m = _SECTION_RE.search(claim)
    if m:
        return 'section', m.start(1), m.end(1), int(m.group(1)), 1
    m = _YEAR_RE.search(claim)
    if m:
        return 'year', m.start(), m.end(), int(m.group(0)), 3
    m = _COUNT_RE.search(claim)
    if m:
        return 'count', m.start(1), m.end(1), int(m.group(1)), 10
    return None


def _numeric_members(claim):
    target = _find_numeric_target(claim)
    if target is None:
        return []
    kind, start, end, value, delta = target
    inc_value = value + delta
    dec_value = value - delta
    inc_text = claim[:start] + str(inc_value) + claim[end:]
    members = [
        {'class': 'numeric-increase', 'text': inc_text, 'tag': f'{kind} {value}->{inc_value}'},
    ]
    if dec_value >= 0:
        dec_text = claim[:start] + str(dec_value) + claim[end:]
        members.append(
            {'class': 'numeric-decrease', 'text': dec_text, 'tag': f'{kind} {value}->{dec_value}'})
    return members


def _find_entity_target(claim):
    m = _ACRONYM_RE.search(claim)
    if m:
        original = m.group(0)
        return m.start(), m.end(), original, _ACRONYM_DECOYS.get(original, _DEFAULT_ACRONYM_DECOY)
    m = _TITLECASE_SPAN_RE.search(claim)
    if m:
        original = m.group(0)
        return m.start(), m.end(), original, _TITLECASE_DECOYS.get(original, _DEFAULT_TITLECASE_DECOY)
    return None


def _entity_members(claim):
    target = _find_entity_target(claim)
    if target is None:
        return []
    start, end, original, decoy = target
    if decoy == original:
        return []
    text = claim[:start] + decoy + claim[end:]
    return [{'class': 'entity-swap', 'text': text, 'tag': f'entity {original}->{decoy}'}]


def perturb_classes(claim):
    """Every class applicable to this specific claim -- never a single first-match pick.
    Returns [] for a claim satisfying none of the three frozen classes' requirements."""
    return _numeric_members(claim) + _entity_members(claim)
