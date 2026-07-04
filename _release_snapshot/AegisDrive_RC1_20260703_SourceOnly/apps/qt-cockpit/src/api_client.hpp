#pragma once

#include <QObject>
#include <QNetworkAccessManager>
#include <QUrl>
#include <QVariantMap>
#include <QVariantList>
#include <functional>

class AegisApiClient : public QObject {
    Q_OBJECT

    // ---- Properties exposed to QML ----
    Q_PROPERTY(QVariantMap cockpitState READ cockpitState NOTIFY cockpitStateChanged)
    Q_PROPERTY(QVariantMap dashboardState READ dashboardState NOTIFY dashboardStateChanged)
    Q_PROPERTY(QVariantList events READ events NOTIFY eventsChanged)
    Q_PROPERTY(QVariantMap gatewayProfile READ gatewayProfile NOTIFY gatewayProfileChanged)
    Q_PROPERTY(QString lastActionResult READ lastActionResult NOTIFY lastActionResultChanged)
    Q_PROPERTY(QVariantList availableReleases READ availableReleases NOTIFY availableReleasesChanged)
    Q_PROPERTY(QVariantMap otaProgress READ otaProgress NOTIFY otaProgressChanged)
    Q_PROPERTY(QVariantMap otaStatus READ otaStatus NOTIFY otaStatusChanged)

public:
    explicit AegisApiClient(QObject* parent = nullptr);

    QVariantMap cockpitState() const { return cockpitState_; }
    QVariantMap dashboardState() const { return dashboardState_; }
    QVariantList events() const { return events_; }
    QVariantMap gatewayProfile() const { return gatewayProfile_; }
    QString lastActionResult() const { return lastActionResult_; }
    QVariantList availableReleases() const { return availableReleases_; }
    QVariantMap otaProgress() const { return otaProgress_; }
    QVariantMap otaStatus() const { return otaStatus_; }

    // ---- QML-invokable actions ----
    Q_INVOKABLE void refresh();

    // Vehicle Control — individual signal setters (cockpit inputs)
    Q_INVOKABLE void setVehicleSpeed(int speed);
    Q_INVOKABLE void setVehicleGear(const QString& gear);
    Q_INVOKABLE void setVehicleBattery(int soc);
    Q_INVOKABLE void setVehicleBrake(int pedal);
    Q_INVOKABLE void setVehicleSteering(int angle);
    Q_INVOKABLE void setDoor(const QString& side, bool open);
    Q_INVOKABLE void setNetworkStatus(const QString& status);
    Q_INVOKABLE void resetVehicle();

    // Vehicle Control — generic
    Q_INVOKABLE void writeSignal(const QString& path, const QVariant& value);
    Q_INVOKABLE void applyScenario(const QString& scenario);
    Q_INVOKABLE void resetState();

    // Digital Key
    Q_INVOKABLE void requestDigitalKey(const QString& action, const QString& keyId,
                                       const QString& grantStatus);
    Q_INVOKABLE void requestUnlock();
    Q_INVOKABLE void checkDigitalKey(const QString& keyId);

    // OTA
    // Trigger an OTA install through the Gateway. releaseId selects the published
    // release; campaignId and targetVersion are optional hints. No hardcoded hashes —
    // the Gateway fetches the authoritative manifest from the Cloud API.
    Q_INVOKABLE void installOta(const QString& releaseId,
                                const QString& campaignId = QString(),
                                const QString& targetVersion = QString());
    Q_INVOKABLE void installOtaFull(const QString& installId, const QString& releaseId,
                                     const QString& targetVersion, const QString& manifestHash,
                                     const QString& packageHash, const QString& merkleRoot,
                                     const QString& chunkHashes, const QString& grantId,
                                     const QString& vehicleId, const QString& gatewayId,
                                     const QString& publisherId, int packageSize);
    Q_INVOKABLE void rollbackOta();
    // Fetch published releases from the Cloud API: GET /api/v1/ota/releases
    Q_INVOKABLE void fetchOtaReleases();
    // Poll the Gateway for live OTA progress: GET /gateway/ota/progress
    Q_INVOKABLE void getOtaProgress();
    // Fetch installed version info from the Gateway: GET /gateway/ota/status
    Q_INVOKABLE void getOtaStatus();

    // V2X
    Q_INVOKABLE void injectV2x();
    Q_INVOKABLE void injectV2xFull(const QString& senderId, const QString& msgType,
                                    const QString& nonce, int supportCount,
                                    bool isReplay, bool isExpired, bool isUnknown);
    Q_INVOKABLE void checkV2xMessage(const QString& senderId, const QString& nonce,
                                      int supportCount);

    // Events
    Q_INVOKABLE void clearEvents();
    Q_INVOKABLE void fetchEvents();

signals:
    void cockpitStateChanged();
    void dashboardStateChanged();
    void eventsChanged();
    void gatewayProfileChanged();
    void lastActionResultChanged();
    void actionCompleted(const QString& action, const QString& result);
    void availableReleasesChanged();
    void otaProgressChanged();
    void otaStatusChanged();

private:
    void getJson(const QUrl& url,
                  const std::function<void(const QVariantMap&)>& done);
    void postJson(const QUrl& url, const QVariantMap& payload,
                  const std::function<void(const QVariantMap&)>& done);

    QNetworkAccessManager network_;
    QVariantMap cockpitState_;
    QVariantMap dashboardState_;
    QVariantList events_;
    QVariantMap gatewayProfile_;
    QString lastActionResult_;
    QVariantList availableReleases_;
    QVariantMap otaProgress_;
    QVariantMap otaStatus_;
    QString simulatorBase_;
    QString gatewayBase_;
    QString cloudApiBase_;
};
