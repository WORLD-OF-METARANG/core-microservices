import unittest
from pathlib import Path
ROOT = Path(__file__).resolve().parents[1]
class TestCoreMicroservicesAuditBaseline(unittest.TestCase):
    def test_go_workspace_and_k8s_manifests_present(self):
        self.assertTrue((ROOT / "go.work").is_file())
        self.assertTrue((ROOT / "k8s").is_dir())
        self.assertTrue((ROOT / ".github/workflows/metarang-core.yml").is_file())
if __name__ == "__main__":
    unittest.main()
