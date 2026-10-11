"""Verify the deployment image through public HTTP and restart behavior."""
import re
import socket
import subprocess
import time
import urllib.error
import urllib.parse
import urllib.request
import uuid

IMAGE = "localhost/print-next:review"
PASSWORD = "image-test-password"
SESSION_KEY = "image-test-session-key"


class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, request, stream, code, message, headers, new_url):
        return None


HTTP = urllib.request.build_opener(NoRedirect)


def command(*arguments):
    return subprocess.run(["podman", *arguments], capture_output=True, text=True, check=True).stdout.strip()


def request(base, path, form=None, cookie=None):
    encoded = urllib.parse.urlencode(form).encode() if form is not None else None
    headers = {"Cookie": cookie} if cookie else {}
    query = urllib.request.Request(base + path, data=encoded, headers=headers)
    try:
        response = HTTP.open(query, timeout=5)
    except urllib.error.HTTPError as error:
        response = error
    with response:
        return response.status, response.headers, response.read().decode()


def unlock(base):
    status, headers, _ = request(base, "/login", {"password": PASSWORD})
    assert status == 303
    cookie = headers["Set-Cookie"].split(";", 1)[0]
    status, _, page = request(base, "/", cookie=cookie)
    assert status == 200
    return cookie, re.search(r'data-csrf="([^"]+)"', page)[1]


def start(name, volume, port):
    command("run", "-d", "--name", name, "--network=host", "-v", volume + ":/data",
            "-e", "HOUSEHOLD_PASSWORD=" + PASSWORD, "-e", "SESSION_KEY=" + SESSION_KEY,
            "-e", f"LISTEN_ADDRESS=127.0.0.1:{port}", IMAGE)
    base = f"http://127.0.0.1:{port}"
    for _ in range(100):
        try:
            if request(base, "/health")[0] == 200:
                return base
        except (OSError, urllib.error.URLError):
            pass
        time.sleep(0.1)
    raise AssertionError("image did not become healthy")


def main():
    identifier = uuid.uuid4().hex[:12]
    volume, name = "print-next-smoke-" + identifier, "print-next-smoke-" + identifier
    with socket.socket() as listener:
        listener.bind(("127.0.0.1", 0))
        port = listener.getsockname()[1]
    command("volume", "create", volume)
    try:
        base = start(name, volume, port)
        cookie, csrf = unlock(base)
        status, _, _ = request(base, "/queue/add", {"csrf": csrf, "url": "https://www.printables.com/model/7654", "title": "Image test clip"}, cookie)
        assert status == 303
        command("stop", name)
        command("rm", name)
        base = start(name, volume, port)
        cookie, _ = unlock(base)
        assert "Image test clip" in request(base, "/", cookie=cookie)[2]
        assert "Thingiverse is unavailable" in request(base, "/search/source?source=Thingiverse&q=clip", cookie=cookie)[2]
        assert PASSWORD not in command("logs", name)
        process_identity = command("exec", name, "grep", "^Uid:", "/proc/1/status").split()[1:]
        assert process_identity == ["10001"] * 4
        print("Image smoke passed: health, protected queue, restart persistence, missing token, and non-root runtime.")
    finally:
        subprocess.run(["podman", "rm", "-f", name], capture_output=True, check=False)
        subprocess.run(["podman", "volume", "rm", volume], capture_output=True, check=False)
    missing = subprocess.run(["podman", "run", "--rm", "--network=host", IMAGE], capture_output=True, text=True, check=False)
    assert missing.returncode != 0 and "password and signing key are required" in missing.stderr
    print("Missing required secrets fail startup.")


if __name__ == "__main__":
    main()
