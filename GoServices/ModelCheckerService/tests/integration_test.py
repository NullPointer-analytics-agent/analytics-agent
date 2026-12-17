import json
import unittest
import urllib.request
import urllib.error
from pathlib import Path

URL = "http://localhost:8080/check"
MODELS = Path(__file__).parent / "models"

def send_model(filename):
    data = (MODELS / filename).read_bytes()
    request = urllib.request.Request(
        URL,
        data=data,
        headers={"Content-Type": "application/json"},
        method="POST"
    )
    try:
        with urllib.request.urlopen(request, timeout=240) as response:
            return response.status, json.load(response)
    except urllib.error.HTTPError as error:
        with error:
            return error.code, json.load(error)

class ModelCheckerTests(unittest.TestCase):
    def check_model(self, filename, expected):
        code, response = send_model(filename)
        self.assertEqual(code, 200)
        self.assertEqual(response["status"], "CHECK_COMPLETED")
        self.assertEqual(response["engine"], "TLC")
        results = response["results"]
        self.assertEqual(len(results), len(expected))
        for index, status in enumerate(expected):
            self.assertEqual(results[index]["property_id"], f"Property{index + 1}")
            self.assertEqual(results[index]["status"], status)
        return results

    def test_file_upload(self):
        results = self.check_model("file_upload.json", [
            "PROPERTY_VIOLATED",
            "PROPERTY_HOLDS",
            "PROPERTY_VIOLATED",
            "PROPERTY_HOLDS",
            "PROPERTY_HOLDS",
            "PROPERTY_VIOLATED",
            "PROPERTY_VIOLATED"
        ])
        steps = results[0]["counterexample"]["steps"]
        self.assertEqual(len(steps), 3)
        self.assertEqual(steps[-1]["transition"], "SkipValidation")
        self.assertEqual(steps[-1]["state"]["status"], "Completed")
        self.assertFalse(steps[-1]["state"]["file_valid"])
        self.assertEqual(results[2]["counterexample"]["steps"][-1]["state"], {
            "status": "Completed",
            "file_valid": False
        })
        witness = results[4]["witness"]["steps"]
        self.assertEqual(len(witness), 4)
        self.assertEqual(witness[-1]["transition"], "Finish")
        self.assertTrue(witness[-1]["state"]["file_valid"])
        self.assertEqual(
            results[6]["counterexample"]["steps"][-1]["state"]["status"],
            "Completed"
        )

    def test_deadlock_free(self):
        results = self.check_model("deadlock_free.json", [
            "PROPERTY_HOLDS",
            "PROPERTY_HOLDS",
            "PROPERTY_HOLDS",
            "PROPERTY_VIOLATED",
            "PROPERTY_HOLDS"
        ])
        steps = results[2]["witness"]["steps"]
        values = [step["state"]["x"] for step in steps]
        self.assertEqual(values, [-1, 0, 1])

    def test_initial_violation(self):
        results = self.check_model("initial_violation.json", [
            "PROPERTY_VIOLATED",
            "PROPERTY_VIOLATED",
            "PROPERTY_HOLDS"
        ])
        expected = [
            {
                "number": 0,
                "state": {"approved": False}
            }
        ]
        self.assertEqual(results[0]["counterexample"]["steps"], expected)
        self.assertEqual(results[1]["counterexample"]["steps"], expected)
        self.assertEqual(results[2]["witness"]["steps"], expected)

    def test_parsed_model(self):
        results = self.check_model("parsed_model.json", [
            "PROPERTY_VIOLATED",
            "PROPERTY_VIOLATED",
            "PROPERTY_HOLDS",
            "PROPERTY_VIOLATED"
        ])
        expected = [
            {
                "number": 0,
                "state": {"approved": False}
            },
            {
                "number": 1,
                "transition": "Approve",
                "state": {"approved": True}
            }
        ]
        self.assertEqual(results[0]["counterexample"]["steps"], expected)
        self.assertEqual(results[1]["counterexample"]["steps"], expected)
        self.assertEqual(results[2]["witness"]["steps"], expected)
        self.assertEqual(results[3]["counterexample"]["steps"], expected)

    def test_invalid_model(self):
        code, response = send_model("invalid_model.json")
        self.assertEqual(code, 400)
        self.assertEqual(response["status"], "MODEL_INVALID")
        self.assertIn("unknown variable", response["error"])

if __name__ == "__main__":
    unittest.main()