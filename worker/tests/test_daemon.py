"""Tests for worker daemon CLI helpers."""

import pytest
from computeharbor_worker.daemon import _parse_node_labels


def test_parse_node_labels_basic() -> None:
    assert _parse_node_labels("provider=aws,region=us-east-1") == {
        "provider": "aws",
        "region": "us-east-1",
    }


def test_parse_node_labels_trims_and_ignores_empty() -> None:
    assert _parse_node_labels(" provider = aws ,, region=us-west-2 ") == {
        "provider": "aws",
        "region": "us-west-2",
    }


def test_parse_node_labels_rejects_malformed() -> None:
    with pytest.raises(ValueError, match="key=value"):
        _parse_node_labels("provider")
    with pytest.raises(ValueError, match="key=value"):
        _parse_node_labels("=aws")
    with pytest.raises(ValueError, match="key=value"):
        _parse_node_labels("provider=")
