"""The widened wrong-value negative generator (24RETR-P22, D-22 Part A).

Frozen call surface: gates/wrongvalue-perturb/CONTRACT.md. Builder-lane implementation against
a reviewer-authored, pre-frozen gate -- see that CONTRACT for the property this module must hold.
Does not touch, import, or replace the six frozen perturb() copies under ops/*-evidence/.

24RETR-P21 round 2 (2026-09-26): the P21 bake-off's own diagnosis (eval/phase2/BAKEOFF-RESULTS.md)
measured the distilled student false-accepting at 32.3% on negative SHAPES this generator never
produced, vs 8.3% on the three it does (entity-swap, numeric-increase, numeric-decrease) -- narrow-
negative overfitting, not a distillation ceiling. negation-flip/added-attribution/partial-support
below are added to widen the shapes the training corpus's negative half actually covers, mirroring
the three highest-count, highest-incumbent-contrast shapes the diagnosis named
(eval/goldset/verifier/cases.json's `negation flips`/`added attribution`/`partial support` families).
Same shared-generator discipline as the rest of this module (D-25 binding 2): one perturb_classes(),
not a fork; DETERMINISTIC (no random, no wall-clock -- G-WVP-d's own requirement, extended to these
three the same way).
"""
import hashlib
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


_AUX_VERBS = ['cannot', 'does', 'did', 'is', 'was', 'were', 'are', 'has', 'have', 'had',
              'will', 'would', 'can', 'could', 'shall', 'should', 'must', 'may', 'might']
_AUX_VERB_RE = re.compile(r'\b(' + '|'.join(_AUX_VERBS) + r')\b')

# The INSERTION path (no existing negation cue) is more conservative than the removal path above:
# "has"/"have"/"had" are ambiguous without a real parse -- as a perfect-aspect auxiliary ("has stated")
# inserting "not" after is fine ("has not stated"), but as a main verb of possession ("has a duty")
# it produces archaic, ungrammatical-reading English ("has not a duty" / "have not a duty"). Excluded
# here; still included in _AUX_VERB_RE above for the (safe either way) removal direction, where the
# claim's own author already resolved which sense was meant.
_AUX_VERBS_FOR_INSERTION = ['cannot', 'does', 'did', 'is', 'was', 'were', 'are',
                            'will', 'would', 'can', 'could', 'shall', 'should', 'must', 'may', 'might']
_AUX_VERB_INSERTION_RE = re.compile(r'\b(' + '|'.join(_AUX_VERBS_FOR_INSERTION) + r')\b')

# Removal patterns strip ONLY the negation token itself, keeping any auxiliary in place -- "is not X"
# -> "is X" (correct); "does not X" -> "does X" (grammatical, an emphatic affirmative -- the earlier
# draft deleted the auxiliary TOO, "does not operate" -> "operate", which drops subject-verb agreement
# entirely and reads as broken English, not merely false). "cannot" is one word, not a separable
# cue -- replaced whole, with "can".
_NEGATION_REMOVE = [
    (re.compile(r'\bcannot\b'), 'can'),
    (re.compile(r'\bno longer\b'), ''),
    (re.compile(r'\bnever\b'), ''),
    (re.compile(r'\bnot\b'), ''),
]


def _negation_members(claim):
    """negation-flip: inverts a stated relation, mirroring eval/goldset/verifier/cases.json's
    `negation flips` shape (verif-negflip-11/-12: a bare 'not' deleted; the inverse direction --
    inserting 'not' after the claim's own first modal/auxiliary -- covers a claim with no existing
    negation cue). Exactly one member either way; a claim satisfying neither requirement (no negation
    cue AND no recognizable auxiliary/modal verb) yields no member, same convention as the other
    classes."""
    for pattern, replacement in _NEGATION_REMOVE:
        m = pattern.search(claim)
        if not m:
            continue
        text = claim[:m.start()] + replacement + claim[m.end():]
        text = re.sub(r'\s+', ' ', text).strip()
        text = re.sub(r'\s+([.,])', r'\1', text)  # a removed word can leave a space before punctuation
        return [{'class': 'negation-flip', 'text': text, 'tag': f"negation removed: {m.group(0)!r}"}]
    m = _AUX_VERB_INSERTION_RE.search(claim)
    if m:
        text = claim[:m.end()] + ' not' + claim[m.end():]
        return [{'class': 'negation-flip', 'text': text, 'tag': f"negation inserted after {m.group(0)!r}"}]
    return []


# Fixed decoy tables, same posture as _ACRONYM_DECOYS/_TITLECASE_DECOYS above: a small table, picked
# deterministically FROM THE CLAIM'S OWN CONTENT (never Python's built-in hash() -- randomized per
# process by PYTHONHASHSEED unless disabled, which would break G-WVP-d's "fresh process, same result"
# requirement) so repeated calls agree without every claim collapsing onto the same literal suffix.
_ATTRIBUTION_DECOYS = [
    "as confirmed in the Intelligence and Security Committee's annual report",
    'according to a Ministry of Defence briefing',
    'as documented by the National Cyber Security Centre',
    'per an internal government assessment',
]
_OVERCLAIM_DECOYS = [
    'an assessment later corroborated by a follow-up review',
    'a detail independently verified through separate channels',
    'a finding subsequent analysis confirmed in full',
    'a fact later verified through additional investigation',
]


def _stable_index(claim, n):
    """A deterministic (same claim -> same index, every process, forever) pick, per G-WVP-d."""
    digest = hashlib.sha256(claim.encode('utf-8')).digest()
    return digest[0] % n


def _added_attribution_members(claim):
    """added-attribution: appends an unsupported source/authority attribution, mirroring isc-russia-1
    / verif-addedattr-01/-03/-04's shape (a citation, report, or institutional affiliation the passage
    never states). Unconditionally applicable -- any claim can have an unsupported attribution
    appended to it, so unlike numeric/entity-swap this class has no precondition and always fires."""
    decoy = _ATTRIBUTION_DECOYS[_stable_index(claim, len(_ATTRIBUTION_DECOYS))]
    text = claim.rstrip('.') + ', ' + decoy + '.'
    return [{'class': 'added-attribution', 'text': text, 'tag': f'attribution added: {decoy!r}'}]


def _partial_support_members(claim):
    """partial-support: asserts more than the premise grounds, mirroring verif-partial-01/-02's shape
    (an extra fact or qualifier tacked onto an otherwise-grounded claim). Unconditionally applicable,
    same reasoning as added-attribution -- distinguished from it by asserting an over-generalization/
    uniqueness claim rather than naming a source."""
    decoy = _OVERCLAIM_DECOYS[_stable_index(claim, len(_OVERCLAIM_DECOYS))]
    text = claim.rstrip('.') + ', ' + decoy + '.'
    return [{'class': 'partial-support', 'text': text, 'tag': f'overclaim added: {decoy!r}'}]


def perturb_classes(claim):
    """Every class applicable to this specific claim -- never a single first-match pick.
    Returns [] only if a claim satisfies none of the classes with a precondition (numeric-*,
    entity-swap, negation-flip); added-attribution and partial-support have no precondition and
    always contribute a member."""
    return (_numeric_members(claim) + _entity_members(claim) + _negation_members(claim)
            + _added_attribution_members(claim) + _partial_support_members(claim))
