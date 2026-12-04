import sys


def count_words(text: str) -> int:
    return len(text.split())


def main() -> None:
    text = sys.stdin.read()
    print(count_words(text))
