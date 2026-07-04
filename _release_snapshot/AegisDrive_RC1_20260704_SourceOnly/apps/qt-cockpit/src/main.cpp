#include <QGuiApplication>
#include <QQmlApplicationEngine>
#include <QQmlContext>
#include <QQuickStyle>

#include "api_client.hpp"

int main(int argc, char *argv[]) {
    QQuickStyle::setStyle("Basic");
    QGuiApplication app(argc, argv);
    QQmlApplicationEngine engine;
    AegisApiClient apiClient;
    engine.rootContext()->setContextProperty("apiClient", &apiClient);
    engine.load(QUrl::fromLocalFile(QStringLiteral(AEGIS_QML_DIR) + "/Main.qml"));
    if (engine.rootObjects().isEmpty()) {
        return 1;
    }
    return app.exec();
}
