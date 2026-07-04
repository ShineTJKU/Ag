# Source

- cppqtdev/Tesla: https://github.com/cppqtdev/Tesla
- Related Qt HMI reference: https://github.com/cppqtdev/Qt-HMI-Display-UI

Use in AegisDrive:

- QML cockpit shell and panels live in `apps/qt-cockpit/qml`.
- `ApiClient` calls simulator and Gateway HTTP APIs only.
- The cockpit never writes Cloud, MySQL, or Besu directly.
