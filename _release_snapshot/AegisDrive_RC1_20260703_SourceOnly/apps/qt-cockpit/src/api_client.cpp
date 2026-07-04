#include "api_client.hpp"

#include <QDateTime>
#include <QJsonDocument>
#include <QJsonObject>
#include <QJsonArray>
#include <QNetworkReply>
#include <QNetworkRequest>
#include <QProcessEnvironment>

AegisApiClient::AegisApiClient(QObject* parent) : QObject(parent) {
    const auto env = QProcessEnvironment::systemEnvironment();
    simulatorBase_ = env.value("AEGIS_SIMULATOR_URL", "http://127.0.0.1:8400");
    gatewayBase_ = env.value("AEGIS_GATEWAY_URL", "http://127.0.0.1:8200");
    cloudApiBase_ = env.value("AEGIS_CLOUD_API_URL",
                              env.value("AEGIS_CLOUD_BASE_URL", "http://127.0.0.1:8000"));
}

namespace {
bool responseOk(const QVariantMap& body) {
    if (body.contains("ok")) {
        return body.value("ok").toBool();
    }
    if (body.contains("success")) {
        return body.value("success").toBool();
    }
    return false;
}
}

// =========================================================================
// Main refresh — fetch cockpit state + events + gateway profile
// =========================================================================
void AegisApiClient::refresh() {
    // Cockpit state (primary)
    getJson(QUrl(simulatorBase_ + "/simulator/cockpit/state"), [this](const QVariantMap& body) {
        cockpitState_ = body;
        // Backward-compat: also keep dashboardState
        dashboardState_ = body.value("vehicle").toMap();
        emit cockpitStateChanged();
        emit dashboardStateChanged();
    });

    // Events
    getJson(QUrl(simulatorBase_ + "/simulator/events"), [this](const QVariantMap& body) {
        events_ = body.value("events").toList();
        emit eventsChanged();
    });

    // Gateway profile
    getJson(QUrl(gatewayBase_ + "/gateway/profile"), [this](const QVariantMap& body) {
        gatewayProfile_ = body;
        emit gatewayProfileChanged();
    });
}

void AegisApiClient::fetchEvents() {
    getJson(QUrl(simulatorBase_ + "/simulator/events"), [this](const QVariantMap& body) {
        events_ = body.value("events").toList();
        emit eventsChanged();
    });
}

// =========================================================================
// Vehicle Control — individual signal setters (cockpit inputs)
// =========================================================================
void AegisApiClient::setVehicleSpeed(int speed) {
    writeSignal("Vehicle.Speed", speed);
}

void AegisApiClient::setVehicleGear(const QString& gear) {
    writeSignal("Vehicle.Powertrain.Transmission.CurrentGear", gear);
}

void AegisApiClient::setVehicleBattery(int soc) {
    writeSignal("Vehicle.Powertrain.TractionBattery.StateOfCharge.Current", soc);
}

void AegisApiClient::setVehicleBrake(int pedal) {
    writeSignal("Vehicle.Chassis.Brake.PedalPosition", pedal);
}

void AegisApiClient::setVehicleSteering(int angle) {
    writeSignal("Vehicle.Chassis.SteeringWheel.Angle", angle);
}

void AegisApiClient::setDoor(const QString& side, bool open) {
    QString path;
    if (side == "FrontLeft")       path = "Vehicle.Body.Doors.FrontLeft.IsOpen";
    else if (side == "FrontRight") path = "Vehicle.Body.Doors.FrontRight.IsOpen";
    else                            path = "Vehicle.Body.Doors." + side + ".IsOpen";
    writeSignal(path, open);
}

void AegisApiClient::setNetworkStatus(const QString& status) {
    writeSignal("AegisDrive.Network.Status", status);
}

void AegisApiClient::resetVehicle() {
    resetState();
}

// =========================================================================
// Vehicle Control — generic
// =========================================================================
void AegisApiClient::writeSignal(const QString& path, const QVariant& value) {
    QVariantMap sigMap;
    sigMap[path] = value;
    postJson(QUrl(simulatorBase_ + "/simulator/signals"),
             {{"signals", sigMap}},
             [this, path](const QVariantMap& body) {
        lastActionResult_ = QString("SIGNAL %1 = %2").arg(path, responseOk(body) ? "OK" : "FAIL");
        emit lastActionResultChanged();
        emit actionCompleted("signal", lastActionResult_);
        refresh();
    });
}

void AegisApiClient::applyScenario(const QString& scenario) {
    postJson(QUrl(simulatorBase_ + "/simulator/scenarios/apply"),
             {{"scenario", scenario}},
             [this, scenario](const QVariantMap& body) {
        lastActionResult_ = QString("SCENARIO %1: %2").arg(scenario, responseOk(body) ? "APPLIED" : "FAILED");
        emit lastActionResultChanged();
        emit actionCompleted("scenario", lastActionResult_);
        refresh();
    });
}

void AegisApiClient::resetState() {
    postJson(QUrl(simulatorBase_ + "/simulator/state/reset"), {},
             [this](const QVariantMap&) {
        lastActionResult_ = "STATE RESET";
        emit lastActionResultChanged();
        emit actionCompleted("reset", "OK");
        refresh();
    });
}

// =========================================================================
// Digital Key
// =========================================================================
void AegisApiClient::requestUnlock() {
    requestDigitalKey("UNLOCK", "GRANT-DK-KEY-001-cloud", "ACTIVE");
}

void AegisApiClient::checkDigitalKey(const QString& keyId) {
    // Determine grant_status from key_id pattern for test scenarios
    QString grantStatus = "ACTIVE";
    if (keyId.contains("REVOKED", Qt::CaseInsensitive))  grantStatus = "REVOKED";
    else if (keyId.contains("EXPIRED", Qt::CaseInsensitive))  grantStatus = "EXPIRED";
    else if (keyId.contains("NONEXIST", Qt::CaseInsensitive)) grantStatus = "MISSING";
    requestDigitalKey("UNLOCK", keyId, grantStatus);
}

void AegisApiClient::requestDigitalKey(const QString& action, const QString& keyId,
                                        const QString& grantStatus) {
    QVariantMap payload{
        {"action", action},
        {"key_id", keyId},
        {"nonce", "qt-" + action.toLower() + "-" + QString::number(QDateTime::currentSecsSinceEpoch())},
        {"timestamp", QDateTime::currentDateTimeUtc().toString(Qt::ISODate)},
        {"grant_status", grantStatus},
    };
    postJson(QUrl(simulatorBase_ + "/simulator/digital-key/request"), payload,
             [this, action](const QVariantMap& body) {
        auto decision = body.value("decision", "UNKNOWN").toString();
        auto reason = body.value("reason_code", "").toString();
        lastActionResult_ = QString("DK %1: %2 %3").arg(action, decision, reason);
        emit lastActionResultChanged();
        emit actionCompleted("digital-key", lastActionResult_);
        refresh();
    });
}

// =========================================================================
// OTA
// =========================================================================
void AegisApiClient::installOta(const QString& releaseId,
                                const QString& campaignId,
                                const QString& targetVersion) {
    if (releaseId.isEmpty()) {
        lastActionResult_ = "OTA: missing release_id";
        emit lastActionResultChanged();
        emit actionCompleted("ota", lastActionResult_);
        return;
    }
    // Build install request dynamically — NO hardcoded hashes.
    // The Gateway fetches the authoritative manifest from the Cloud API and
    // derives vehicle_id / gateway_id from the verified gateway profile.
    QVariantMap payload;
    payload["release_id"] = releaseId;
    const QString installId = QString("QT-OTA-%1-%2")
        .arg(releaseId)
        .arg(QString::number(QDateTime::currentSecsSinceEpoch()));
    payload["install_id"] = installId;
    if (!campaignId.isEmpty())   payload["campaign_id"] = campaignId;
    if (!targetVersion.isEmpty()) payload["target_version"] = targetVersion;
    payload["access_token"] = QString();
    // OTA MUST go through Gateway, not direct to Simulator
    postJson(QUrl(gatewayBase_ + "/gateway/ota/install"), payload,
             [this, releaseId](const QVariantMap& body) {
        auto status = body.value("install_status", body.value("decision", "UNKNOWN")).toString();
        auto reason = body.value("reason_code", "").toString();
        lastActionResult_ = QString("OTA: %1 %2").arg(status, reason);
        emit lastActionResultChanged();
        emit actionCompleted("ota", lastActionResult_);
        // Immediately poll progress so the UI reflects the result
        getOtaProgress();
        getOtaStatus();
        refresh();
    });
}

// DEV_ONLY: This method is retained for developer test harnesses (e.g.
// TestConsoleWindow) that need to inject pre-computed hashes. The production
// Qt OTA page MUST use installOta() instead, which lets the Gateway compute
// all hashes from the real manifest and chunks. Do NOT call this from the
// production OTA UI.
void AegisApiClient::installOtaFull(const QString& installId, const QString& releaseId,
                                     const QString& targetVersion, const QString& manifestHash,
                                     const QString& packageHash, const QString& merkleRoot,
                                     const QString& chunkHashes, const QString& grantId,
                                     const QString& vehicleId, const QString& gatewayId,
                                     const QString& publisherId, int packageSize) {
    QVariantMap payload;
    payload["install_id"] = installId;
    payload["release_id"] = releaseId;
    payload["target_version"] = targetVersion;
    payload["grant_id"] = grantId;
    payload["vehicle_id"] = vehicleId;
    payload["gateway_id"] = gatewayId;
    payload["manifest_hash"] = manifestHash;
    payload["package_hash"] = packageHash;
    payload["merkle_root"] = merkleRoot;
    payload["chunk_hashes"] = chunkHashes.split(",", Qt::SkipEmptyParts);
    const auto chunks = chunkHashes.split(",", Qt::SkipEmptyParts);
    payload["chunk_hash"] = chunks.isEmpty() ? QString() : chunks.first();
    payload["package_size"] = packageSize;
    payload["publisher_id"] = publisherId;
    // OTA MUST go through Gateway, not direct to Simulator
    postJson(QUrl(gatewayBase_ + "/gateway/ota/install"), payload,
             [this](const QVariantMap& body) {
        auto status = body.value("install_status", body.value("decision", "UNKNOWN")).toString();
        auto reason = body.value("reason_code", "").toString();
        lastActionResult_ = QString("OTA: %1 %2").arg(status, reason);
        emit lastActionResultChanged();
        emit actionCompleted("ota", lastActionResult_);
        refresh();
    });
}

void AegisApiClient::fetchOtaReleases() {
    getJson(QUrl(cloudApiBase_ + "/api/v1/ota/releases?status=PUBLISHED"),
            [this](const QVariantMap& body) {
        // Cloud API returns {"success":true,"data":[...],"request_id":"..."}
        // getJson() always parses the body as a JSON object (QVariantMap), so
        // the releases array lives under the "data" (or "releases") key.
        QVariantList releases;
        if (body.contains("data") && body.value("data").canConvert<QVariantList>()) {
            releases = body.value("data").toList();
        } else if (body.contains("releases") && body.value("releases").canConvert<QVariantList>()) {
            releases = body.value("releases").toList();
        }
        availableReleases_ = releases;
        emit availableReleasesChanged();
        lastActionResult_ = QString("OTA: fetched %1 published releases").arg(releases.size());
        emit lastActionResultChanged();
    });
}

void AegisApiClient::getOtaProgress() {
    getJson(QUrl(gatewayBase_ + "/gateway/ota/progress"),
            [this](const QVariantMap& body) {
        otaProgress_ = body.value("progress", body).toMap();
        emit otaProgressChanged();
    });
}

void AegisApiClient::getOtaStatus() {
    getJson(QUrl(gatewayBase_ + "/gateway/ota/status"),
            [this](const QVariantMap& body) {
        otaStatus_ = body.value("status", body).toMap();
        emit otaStatusChanged();
    });
}

void AegisApiClient::rollbackOta() {
    postJson(QUrl(simulatorBase_ + "/simulator/ota/rollback"), {},
             [this](const QVariantMap& body) {
        lastActionResult_ = QString("OTA ROLLBACK: %1").arg(
            responseOk(body) ? "OK" : "FAIL");
        emit lastActionResultChanged();
        emit actionCompleted("ota-rollback", lastActionResult_);
        refresh();
    });
}

// =========================================================================
// V2X
// =========================================================================
void AegisApiClient::injectV2x() {
    injectV2xFull("GRANT-V2X-RSU-001-cloud", "BSM", "qt-v2x-" + QString::number(QDateTime::currentSecsSinceEpoch()),
                   1, false, false, false);
}

void AegisApiClient::checkV2xMessage(const QString& senderId, const QString& nonce,
                                      int supportCount) {
    // Determine test flags from nonce/senderId patterns
    bool isReplay  = nonce.contains("replay",  Qt::CaseInsensitive) || nonce.contains("nonce-001");
    bool isExpired = nonce.contains("expired", Qt::CaseInsensitive);
    bool isUnknown = senderId.contains("UNKNOWN", Qt::CaseInsensitive);

    injectV2xFull(senderId, "BSM", nonce, supportCount, isReplay, isExpired, isUnknown);
}

void AegisApiClient::injectV2xFull(const QString& senderId, const QString& msgType,
                                    const QString& nonce, int supportCount,
                                    bool isReplay, bool isExpired, bool isUnknown) {
    QVariantMap payload{
        {"sender_id", isUnknown ? "GRANT-V2X-RSU-UNKNOWN-cloud" : senderId},
        {"message_type", msgType},
        {"nonce", nonce},
        {"support_count", supportCount},
        {"threshold", 2},
    };

    if (isReplay) {
        payload["replay"] = true;
    }
    if (isExpired) {
        payload["freshness_expired"] = true;
    }

    postJson(QUrl(simulatorBase_ + "/simulator/v2x/message"), payload,
             [this](const QVariantMap& body) {
        auto decision = body.value("decision", "UNKNOWN").toString();
        auto reason = body.value("reason_code", "").toString();
        lastActionResult_ = QString("V2X: %1 %2").arg(decision, reason);
        emit lastActionResultChanged();
        emit actionCompleted("v2x", lastActionResult_);
        refresh();
    });
}

// =========================================================================
// Events
// =========================================================================
void AegisApiClient::clearEvents() {
    postJson(QUrl(simulatorBase_ + "/simulator/events/clear"), {},
             [this](const QVariantMap&) {
        lastActionResult_ = "EVENTS CLEARED";
        emit lastActionResultChanged();
        emit actionCompleted("events-clear", "OK");
        refresh();
    });
}

// =========================================================================
// HTTP helpers
// =========================================================================
void AegisApiClient::getJson(const QUrl& url,
                              const std::function<void(const QVariantMap&)>& done) {
    auto* reply = network_.get(QNetworkRequest(url));
    connect(reply, &QNetworkReply::finished, this, [reply, done]() {
        const auto body = QJsonDocument::fromJson(reply->readAll()).object().toVariantMap();
        reply->deleteLater();
        done(body);
    });
}

void AegisApiClient::postJson(const QUrl& url, const QVariantMap& payload,
                               const std::function<void(const QVariantMap&)>& done) {
    QNetworkRequest request(url);
    request.setHeader(QNetworkRequest::ContentTypeHeader, "application/json");
    auto* reply = network_.post(request,
                                 QJsonDocument::fromVariant(payload).toJson(QJsonDocument::Compact));
    connect(reply, &QNetworkReply::finished, this, [reply, done]() {
        const auto body = QJsonDocument::fromJson(reply->readAll()).object().toVariantMap();
        reply->deleteLater();
        done(body);
    });
}
