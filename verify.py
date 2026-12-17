"""Compare pvtr outcomes with the committed reports and the offline lesson."""
import json
import pathlib
import subprocess
import tempfile

root = pathlib.Path(__file__).resolve().parent
html = (root / 'index.html').read_text()
logs = json.loads(html.split('id="recordings">', 1)[1].split('</script>', 1)[0])
temp = tempfile.TemporaryDirectory()
bins = pathlib.Path(temp.name) / 'bin'
bins.mkdir(parents=True, exist_ok=True)


def call(*args, expected=0):
    r = subprocess.run(args, cwd=root)
    if r.returncode != expected:
        raise SystemExit(f"{args} returned {r.returncode}, expected {expected}")


def assessment(path, target):
    d = json.loads(path.read_text())
    suite, = d['evaluation-suites']
    control, = suite['control-evaluations']['evaluations']
    item, = control['assessment-logs']
    if d['service-name'] != target or suite['catalog-id'] != 'TOUR':
        raise SystemExit(f"Wrong target or catalog in {path}")
    return item


call('go', 'test', './...')
call('go', 'build', '-o', 'review-lab', '.')
call('pvtr', 'install', '--local', './review-lab', '-b', str(bins))
call('pvtr', 'config', 'validate', '-b', str(bins), '-c', 'config.yml')
for name, result, rc in [('one', 'Passed', 0), ('zero', 'Failed', 1), ('unknown', 'Needs Review', 1)]:
    output = pathlib.Path(temp.name) / 'results' / name / (name + '.json')
    if output.exists():
        raise SystemExit(f'Use a clean checkout or move the old report first: {output}')
    call('pvtr', 'run', '-b', str(bins), '-c', 'config.yml', '--target', name, '-o', 'json', '-w', str(output.parent.parent), expected=rc)
    actual = assessment(output, name)
    saved = assessment(root / 'recorded' / (name + '.json'), name)
    if saved != logs[name] or actual['result'] != result:
        raise SystemExit(f"Result or lesson mismatch for {name}")
    for key in ['requirement', 'result', 'steps', 'message', 'confidence-level', 'steps-executed']:
        if (key in saved) != (key in actual) or saved.get(key) != actual.get(key):
            raise SystemExit(f"{name}: unexpected {key}")
    print(name, result, 'exit', rc, flush=True)
