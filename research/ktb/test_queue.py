import unittest
import tempfile
import pathlib
from research.ktb.queue import KTBQueue, Job

class TestKTBQueue(unittest.TestCase):
    def setUp(self) -> None:
        self.tmpdir = pathlib.Path(tempfile.mkdtemp())
        self.queue_file = self.tmpdir / "queue.json"
        self.queue = KTBQueue(self.queue_file)

    def test_enqueue_dequeue(self):
        job1 = Job(run_id="run1", task_id="t1", payload={"a":1}, artifact_dir=self.tmpdir / "a1")
        job2 = Job(run_id="run2", task_id="t2", payload={"b":2}, artifact_dir=self.tmpdir / "a2")
        self.queue.enqueue(job1)
        self.queue.enqueue(job2)
        qd1 = self.queue.dequeue()
        self.assertIsNotNone(qd1)
        self.assertEqual(qd1.state, "running")
        self.assertEqual(qd1.task_id, "t1")
        self.assertEqual(len(list(self.queue)), 2)
        qd2 = self.queue.dequeue()
        self.assertIsNotNone(qd2)
        self.assertEqual(qd2.task_id, "t2")

    def test_checkpoint_roundtrip(self):
        job1 = Job(run_id="run1", task_id="t1", payload={"a":1}, artifact_dir=self.tmpdir / "a1")
        self.queue.enqueue(job1)
        data = self.queue.checkpoint()
        # load into new queue
        new_queue = KTBQueue(self.queue_file)
        new_queue.load_checkpoint(data)
        self.assertEqual(len(list(new_queue)), 1)
        new_job = next(iter(new_queue))
        self.assertEqual(new_job.run_id, "run1")
        self.assertEqual(new_job.state, "pending")

    def test_no_overlap_rejects_second_heavy_job(self):
        job1 = Job(run_id="run1", task_id="t1", payload={"a":1}, artifact_dir=self.tmpdir / "a1")
        job2 = Job(run_id="run2", task_id="t2", payload={"b":2}, artifact_dir=self.tmpdir / "a2")
        self.queue.enqueue(job1)
        self.queue.dequeue()  # sets job1 to running
        with self.assertRaises(RuntimeError):
            self.queue.enqueue(job2)

if __name__ == "__main__":
    unittest.main()
