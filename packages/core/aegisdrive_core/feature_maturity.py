from enum import Enum

class FeatureMaturity(str, Enum):
    IMPLEMENTED = "IMPLEMENTED"
    PARTIAL = "PARTIAL"
    NOT_IMPLEMENTED = "NOT_IMPLEMENTED"
    PLANNED = "PLANNED"
    DEPRECATED = "DEPRECATED"
