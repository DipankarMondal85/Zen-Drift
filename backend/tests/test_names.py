"""One hero name per player: the same name cannot be taken twice."""

from backend.names import MAX_NAME, clean_name, name_key


def test_case_and_spacing_do_not_make_a_new_name():
    for raw in ("Kiran", "kiran", " KIRAN ", "Ki ran", "Ki  ran"):
        assert name_key(raw) == "kiran", raw


def test_invisible_characters_are_stripped():
    # zero-width space, zero-width joiner, BOM
    for raw in ("Kir\u200ban", "Kir\u200dan", "\ufeffKiran"):
        assert clean_name(raw) == "Kiran"
        assert name_key(raw) == "kiran"


def test_look_alike_digits_fold_to_letters():
    assert name_key("K1ran") == name_key("Klran")
    assert name_key("R0bin") == name_key("robin")


def test_punctuation_and_separators_are_ignored():
    assert name_key("kiran.mondal") == name_key("kiran mondal")
    assert name_key("kiran_mondal") == name_key("Kiran-Mondal")


def test_a_name_is_trimmed_and_capped():
    assert clean_name("   Kiran   ") == "Kiran"
    assert len(clean_name("x" * 80)) == MAX_NAME


def test_control_characters_never_survive():
    assert clean_name("Kir\x00an\n") == "Kiran"
