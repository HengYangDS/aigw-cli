## 1. The selection tests in a job of their own

- [x] 1.1 Declare a matrix job for every native platform without a quality job on both Forges, admitted by the native
      job's source-run conditions, and regenerate the pipelines. Done when `ci project --check` passes and the
      placement test requires each Forge to run, on every platform without a quality job, exactly one job with
      `ci gate selection-matrix` and no native command with the tests outside full quality.
- [x] 1.2 Remove `ci native --selection-matrix`. Done when the native tests show that a native run reaches the
      selection tests only through the full quality graph and that the flag is refused.
