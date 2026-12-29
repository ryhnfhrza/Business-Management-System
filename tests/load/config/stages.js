// Separate, isolated VU stage profiles.
// Each stage must be selected explicitly via STAGE=5vu|10vu|25vu|50vu|100vu.
// 100vu additionally requires CONFIRM_HIGH_LOAD=true in the runner.

export const STAGE_PROFILES = {
  '5vu': [
    { duration: '20s', target: 5 },
    { duration: '1m20s', target: 5 },
    { duration: '20s', target: 0 },
  ],
  '10vu': [
    { duration: '20s', target: 10 },
    { duration: '2m', target: 10 },
    { duration: '20s', target: 0 },
  ],
  '25vu': [
    { duration: '30s', target: 25 },
    { duration: '2m', target: 25 },
    { duration: '30s', target: 0 },
  ],
  '50vu': [
    { duration: '30s', target: 50 },
    { duration: '2m', target: 50 },
    { duration: '30s', target: 0 },
  ],
  '100vu': [
    { duration: '30s', target: 100 },
    { duration: '2m', target: 100 },
    { duration: '30s', target: 0 },
  ],
};

export function getSelectedStages() {
  const stageKey = (__ENV.STAGE || '5vu').toLowerCase();
  const stages = STAGE_PROFILES[stageKey];
  if (!stages) {
    throw new Error(
      `Invalid STAGE "${stageKey}". Allowed values: ${Object.keys(STAGE_PROFILES).join(', ')}`,
    );
  }
  if (stageKey === '100vu' && (__ENV.CONFIRM_HIGH_LOAD || '').toLowerCase() !== 'true') {
    throw new Error('STAGE=100vu requires explicit CONFIRM_HIGH_LOAD=true.');
  }
  return stages;
}
