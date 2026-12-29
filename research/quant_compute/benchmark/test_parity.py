"""Only CPU reference and pure comparison tests; GPU parity is NOT RUN."""
import math
import unittest

from cpu_reference import (WORKLOADS, build_fixture, compare_numeric, compute,
                           digest)
from gpu_backend import run_gpu, unexecuted_gpu_arms
from run_benchmarks import attempt, require_cpu_runtime, summarize


class CPUReferenceTests(unittest.TestCase):
    def test_matrix_manual(self):
        self.assertEqual(compute("matrix_features",
                                 {"x": [[1., 2.], [-1., 0.]],
                                  "weights": [[2., 3.], [4., -1.]]}),
                         [[10., 1.], [-2., -3.]])

    def test_independent_paths_manual(self):
        self.assertEqual(compute("independent_paths",
                                 {"initial": [2., -2.], "decay": .5,
                                  "shocks": [[1., -1.], [0., 2.]]}),
                         [[2., 2., 0.], [-2., -1., 1.5]])

    def test_grid_manual_keeps_every_parameter(self):
        self.assertEqual(compute("finite_grid", {"x": [1., 2.], "target": [2., 4.],
                         "parameters": [[2., 0.], [1., 0.], [0., 1.]]}),
                         [0., 5., 10.])

    def test_repeat_hash_and_immutable_inputs(self):
        for name in WORKLOADS:
            fixture = build_fixture(name)
            original = digest(fixture)
            result = compute(name, fixture)
            self.assertEqual(digest(fixture), original)
            self.assertEqual(digest(result), digest(compute(name, build_fixture(name))))
            self.assertNotEqual(original, digest(build_fixture(name, 1511)))
            self.assertEqual(compare_numeric(result, result)["status"], "PASS")

    def test_nonfinite_and_wrong_shape(self):
        cases = [("matrix_features", {"x": [[math.nan]], "weights": [[1.]]}),
                 ("matrix_features", {"x": [[1., 2.]], "weights": [[1.]]}),
                 ("independent_paths", {"initial": [0.], "decay": math.inf, "shocks": [[1.]]}),
                 ("finite_grid", {"x": [1.], "target": [2.], "parameters": [[1.]]})]
        for name, fixture in cases:
            with self.assertRaises(ValueError):
                compute(name, fixture)

    def test_comparator_explicit_zero_and_failures(self):
        good = compare_numeric([0., 1.], [1e-13, 1. + 1e-13])
        self.assertEqual(good["status"], "PASS")
        self.assertEqual(good["zero_reference"], 1)
        self.assertEqual(compare_numeric([0.], [0.])["max_rel"], None)
        self.assertEqual(compare_numeric([0., 1.], [1e-3, 1.])["status"], "FAIL")
        self.assertEqual(compare_numeric([[1.]], [1.])["status"], "INVALID")
        self.assertEqual(compare_numeric([1.], [math.nan])["status"], "INVALID")

    def test_failure_denominator(self):
        def fail(*_):
            raise ValueError("synthetic failure")
        rows = [attempt("matrix_features", "warmup", 0),
                attempt("matrix_features", "timed", 0),
                attempt("matrix_features", "timed", 1, compute_fn=fail)]
        summary = summarize(rows)
        self.assertEqual((summary["timed_expected"], summary["timed_pass"],
                          summary["timed_failures"]), (2, 1, 1))
        self.assertEqual(rows[-1]["error"], "ValueError")
        self.assertIsNone(rows[-1]["result_sha256"])
        self.assertEqual(rows[-1]["input_sha256"], rows[1]["input_sha256"])
        self.assertEqual(rows[-1]["failed_stage"], "compute")

    def test_exact_runtime_gate(self):
        require_cpu_runtime((3, 12, 3), "CPython", "Linux")
        for version, implementation, system in (
            ((3, 12, 16), "CPython", "Linux"),
            ((3, 12, 2), "CPython", "Linux"),
            ((3, 13, 0), "CPython", "Linux"),
            ((3, 12, 3), "PyPy", "Linux"),
            ((3, 12, 3), "CPython", "Windows"),
        ):
            with self.assertRaises(RuntimeError):
                require_cpu_runtime(version, implementation, system)

    def test_gpu_is_inert_not_a_fallback(self):
        for arm in unexecuted_gpu_arms().values():
            self.assertEqual(arm["status"], "NOT_RUN")
            self.assertEqual(arm["attempts"], 0)
            self.assertIsNone(arm["measurements"])
        with self.assertRaises(RuntimeError):
            run_gpu()


if __name__ == "__main__":
    unittest.main()
