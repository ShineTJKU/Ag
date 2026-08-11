PRODUCT_SOONG_NAMESPACES += \
    packages/overlays/AegisDrive \
    packages/apps/AegisDriveCockpit

PRODUCT_PACKAGES += \
    AegisDriveCockpit \
    AegisDriveSystemUIOverlay

PRODUCT_PACKAGE_OVERLAYS += \
    device/aegisdrive/car/overlay

# The default Home is selected by the product/framework overlay. This is not
# a runtime preferred-home command and must remain a platform build decision.
