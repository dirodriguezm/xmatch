-- name: InsertSwiftDetection :exec
INSERT INTO swift_detections (
    detection_id,
    dataset_id,
    obs_id,
    lsxps_id,
    band,
    corrected_exposure,
    ra,
    ra_pos,
    ra_neg,
    decl,
    decl_pos,
    decl_neg,
    nearest_neighbour,
    det_flag,
    optical_loading_warning,
    stray_light_warning,
    snr,
    cts_in_psf_fit,
    bg_rate_in_psf_fit,
    rate,
    rate_pos,
    rate_neg,
    cts_in_rate,
    mjd
) VALUES (
    ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?
);

-- name: FindSwiftDetectionsByObjectID :many
SELECT
    detection_id,
    dataset_id,
    obs_id,
    lsxps_id,
    band,
    corrected_exposure,
    ra,
    ra_pos,
    ra_neg,
    decl,
    decl_pos,
    decl_neg,
    nearest_neighbour,
    det_flag,
    optical_loading_warning,
    stray_light_warning,
    snr,
    cts_in_psf_fit,
    bg_rate_in_psf_fit,
    rate,
    rate_pos,
    rate_neg,
    cts_in_rate,
    mjd
FROM swift_detections
WHERE lsxps_id = ?;

-- name: FindSwiftDetectionsByObjectIDs :many
SELECT
    detection_id,
    dataset_id,
    obs_id,
    lsxps_id,
    band,
    corrected_exposure,
    ra,
    ra_pos,
    ra_neg,
    decl,
    decl_pos,
    decl_neg,
    nearest_neighbour,
    det_flag,
    optical_loading_warning,
    stray_light_warning,
    snr,
    cts_in_psf_fit,
    bg_rate_in_psf_fit,
    rate,
    rate_pos,
    rate_neg,
    cts_in_rate,
    mjd
FROM swift_detections
WHERE lsxps_id IN (sqlc.slice(lsxps_id));

-- name: GetAllSwiftDetections :many
SELECT
    detection_id,
    dataset_id,
    obs_id,
    lsxps_id,
    band,
    corrected_exposure,
    ra,
    ra_pos,
    ra_neg,
    decl,
    decl_pos,
    decl_neg,
    nearest_neighbour,
    det_flag,
    optical_loading_warning,
    stray_light_warning,
    snr,
    cts_in_psf_fit,
    bg_rate_in_psf_fit,
    rate,
    rate_pos,
    rate_neg,
    cts_in_rate,
    mjd
FROM swift_detections;
