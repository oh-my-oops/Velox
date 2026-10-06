#!/usr/bin/env python3
"""Drives the Velox desktop app through tauri-driver (W3C WebDriver).

usage: e2e.py <out dir> [d1 d2 ...]
Expects the data of android/journeys/test-server.sh. Each scenario prints
PASS/FAIL and saves a screenshot in <out dir>; the run stops at the first
failure, since later scenarios build on earlier ones.
"""
import base64
import json
import os
import subprocess
import sys
import time
import urllib.error
import urllib.request

DRIVER = 'http://127.0.0.1:4444'
APP = '/opt/velox/AppRun'  # inside the container, see setup.sh
SERVER = 'http://127.0.0.1:18099'
ALBUM = 'Velox Test Album'
PLAYLIST = 'Desktop Mix'


def call(method, path, body=None):
    data = json.dumps(body).encode() if body is not None else None
    req = urllib.request.Request(DRIVER + path, data=data, method=method,
                                 headers={'Content-Type': 'application/json'})
    try:
        with urllib.request.urlopen(req, timeout=120) as r:
            return json.load(r)['value']
    except urllib.error.HTTPError as e:
        raise RuntimeError(f'{method} {path}: {e.read().decode()[:400]}') from None


def api_get(path):
    login = json.dumps({'username': 'admin', 'password': 'secret123'}).encode()
    req = urllib.request.Request(SERVER + '/api/auth/login', data=login,
                                 headers={'Content-Type': 'application/json'})
    with urllib.request.urlopen(req) as r:
        token = json.load(r)['data']['access_token']
    req = urllib.request.Request(SERVER + '/api' + path, headers={'Authorization': 'Bearer ' + token})
    with urllib.request.urlopen(req) as r:
        return json.load(r)['data']


def track_id(title):
    return next(t['id'] for t in api_get('/music/tracks?limit=500') if t['title'] == title)


class Fail(Exception):
    pass


class App:
    def __init__(self, out):
        self.out = out
        caps = {'capabilities': {'alwaysMatch': {'tauri:options': {'application': APP}}}}
        self.sid = call('POST', '/session', caps)['sessionId']

    def s(self, method, path, body=None):
        return call(method, f'/session/{self.sid}{path}', body)

    def quit(self):
        call('DELETE', f'/session/{self.sid}')

    def all(self, xpath):
        return [next(iter(e.values())) for e in self.s('POST', '/elements', {'using': 'xpath', 'value': xpath})]

    def find(self, xpath, timeout=20):
        end = time.time() + timeout
        while True:
            for el in self.all(xpath):
                # Not /displayed: WebKit reports `truncate` text as hidden.
                # A zero-size box means a display:none ancestor (the page
                # has a desktop and a mobile mini player).
                rect = self.s('GET', f'/element/{el}/rect')
                if rect['width'] and rect['height']:
                    return el
            if time.time() > end:
                raise Fail(f'not found: {xpath}')
            time.sleep(0.5)

    def click(self, xpath, timeout=20):
        el = self.find(xpath, timeout)
        # Wait until it stops moving: the full-screen player slides up.
        rect = self.s('GET', f'/element/{el}/rect')
        while True:
            time.sleep(0.1)
            now = self.s('GET', f'/element/{el}/rect')
            if now == rect:
                break
            rect = now
        self.s('POST', f'/element/{el}/click', {})

    def type(self, xpath, text):
        el = self.find(xpath)
        self.s('POST', f'/element/{el}/clear', {})
        self.s('POST', f'/element/{el}/value', {'text': text})

    def js(self, script):
        return self.s('POST', '/execute/sync', {'script': script, 'args': []})

    def go(self, path):
        self.js(f"history.pushState({{}}, '', {json.dumps(path)}); dispatchEvent(new PopStateEvent('popstate'))")

    def shot(self, name):
        with open(f'{self.out}/{name}.png', 'wb') as f:
            f.write(base64.b64decode(self.s('GET', '/screenshot')))


def by_text(text, tag='*'):
    return f'//{tag}[normalize-space()={json.dumps(text)}]'


def label(name):
    return f'//button[@aria-label={json.dumps(name)}]'


NOW_PLAYING = "//div[contains(@class, 'z-[60]')]"
TRACK_ROW = "//main//div[@role='button'][.//p[normalize-space()={}]]"

# The music engine keeps its <audio> elements outside the DOM; record them as
# they start playing so the checks can read currentTime and errors.
TRACK_AUDIO = '''
if (!window.__audios) {
  window.__audios = []
  const play = HTMLMediaElement.prototype.play
  HTMLMediaElement.prototype.play = function () {
    if (!window.__audios.includes(this)) window.__audios.push(this)
    return play.apply(this, arguments)
  }
}'''
AUDIO_STATE = '''
return (window.__audios || []).filter(a => !a.paused).map(a => ({
  t: a.currentTime, d: a.duration, err: a.error && a.error.code,
  src: a.currentSrc.replace(/api_key=[^&]+/, 'api_key=…')}))'''


def row(title):
    return TRACK_ROW.format(json.dumps(title))


def playing(app, title, seconds):
    """Checks that exactly one <audio> plays `title` and moves on in real time."""
    # In a fresh container the first play waits a second or two while
    # GStreamer scans its plugins.
    end = time.time() + 10
    first = app.js(AUDIO_STATE)
    while not first and time.time() < end:
        time.sleep(0.2)
        first = app.js(AUDIO_STATE)
    time.sleep(seconds)
    now = app.js(AUDIO_STATE)
    if len(now) != 1 or now[0]['err']:
        raise Fail(f'expected one playing <audio>, got {now}')
    if f'/music/tracks/{track_id(title)}/stream' not in now[0]['src']:
        raise Fail(f'playing {now[0]["src"]}, want {title}')
    if not first or now[0]['t'] - first[0]['t'] < seconds * 0.6:
        raise Fail(f'audio not advancing: {first} -> {now}')
    return now[0]


def sink_inputs():
    engine = os.environ.get('CONTAINER_ENGINE', 'docker')
    r = subprocess.run([engine, 'exec', '-e', 'XDG_RUNTIME_DIR=/tmp/run', 'velox-e2e',
                        'pactl', 'list', 'short', 'sink-inputs'], capture_output=True, text=True)
    if r.returncode:
        raise Fail(f'pactl: {r.stderr.strip()}')
    return [line for line in r.stdout.splitlines() if line.strip()]


def d1_sign_in(app):
    url_field = "//input[@placeholder='http://192.168.1.10:8098']"
    app.find(f"{url_field} | //a[@href='/music']", 30)
    if not app.all(url_field):
        return 'already signed in by an earlier run'
    app.click(by_text('Forgot password?', 'button'))
    app.find("//code[contains(normalize-space(), 'reset-password <username>')]")
    app.type(url_field, SERVER)
    app.type("//input[@placeholder='Username']", 'admin')
    app.type("//input[@placeholder='Password']", 'secret123')
    app.click(by_text('Connect & Sign In', 'button'))
    # A new server greets its admin with the setup wizard.
    skip = by_text('Skip All', 'button')
    app.find(f"{skip} | //a[@href='/music']", 30)
    if app.all(skip):
        app.click(skip)
    app.find("//a[@href='/music']", 30)
    return 'Forgot password? shows the command; signed in, Music is in the nav bar'


def d2_album(app):
    app.click("//a[@href='/music']")
    app.click(f"//a[contains(@href, '/music/albums/')][.//*[normalize-space()='{ALBUM}']]")
    app.find(f"//h1[normalize-space()='{ALBUM}']")
    app.find("//*[contains(normalize-space(), '3 songs')]")
    app.find(by_text('Test Artist', 'a'))
    return f'{ALBUM}: 3 songs by Test Artist'


def d3_play_flac(app):
    app.js(TRACK_AUDIO)
    app.click(row('Morning Light') + "//p[normalize-space()='Morning Light']")
    a = playing(app, 'Morning Light', 4)
    if 'format=flac' in a['src']:
        raise Fail('the FLAC file was transcoded instead of played directly')
    sinks = sink_inputs()
    if not sinks:
        raise Fail('no stream reached the audio server')
    fmt = ' '.join(sinks[0].split()[-3:])
    return f'Morning Light plays directly at {a["t"]:.1f}s, sound reaches the sink ({fmt})'


def d4_lyrics(app):
    app.click(label('Open player'))
    app.click(NOW_PLAYING + by_text('Lyrics', 'button'))
    app.find(NOW_PLAYING + by_text('Open up the window'))
    app.find(NOW_PLAYING + by_text('Let the music play'))
    return 'embedded lyrics shown'


def d5_next(app):
    app.click(NOW_PLAYING + label('Next'))
    app.find(NOW_PLAYING + "//p[normalize-space()='Evening Walk']")
    a = playing(app, 'Evening Walk', 3)
    return f'Next -> Evening Walk, at {a["t"]:.1f}s after 3s'


def d6_auto_advance(app):
    # The track that follows must start right away. WebKitGTK used to hold a
    # preloaded <audio> back for as long as it had been preloaded.
    app.js("const a = window.__audios.find(a => !a.paused); a.currentTime = a.duration - 2")
    ends_at = time.time() + 2
    want = f'/music/tracks/{track_id("Night Drive")}/stream'
    deadline = time.time() + 30
    while True:
        now = app.js(AUDIO_STATE)
        if now and want in now[0]['src'] and now[0]['t'] > 0.3:
            gap = time.time() - now[0]['t'] - ends_at
            break
        if time.time() > deadline:
            raise Fail(f'Night Drive did not start: {now}')
        time.sleep(0.2)
    app.find(NOW_PLAYING + "//p[normalize-space()='Night Drive']")
    if gap > 1.5:
        raise Fail(f'{gap:.1f}s of silence before Night Drive')
    return f'Night Drive started {gap:.2f}s after Evening Walk ended'


def d7_playlist(app):
    if app.all(NOW_PLAYING + label('Close')):
        app.click(NOW_PLAYING + label('Close'))
    app.click(f'({row("Morning Light")}//button)[last()]')
    app.click(by_text('Add to playlist', 'button'))
    existing = f"//button[.//*[normalize-space()='{PLAYLIST}']]"
    app.find("//input[@placeholder='Playlist name']")
    if app.all(existing):
        app.click(existing)
    else:
        app.type("//input[@placeholder='Playlist name']", PLAYLIST)
        app.click(by_text('Create', 'button'))
    app.find(by_text(f'Added to {PLAYLIST}'))
    return f'toast: Added to {PLAYLIST}'


def d8_preferences(app):
    # Saving used to fail with a 500 (user_preferences referenced a missing
    # livetv_channels table). The page shows no message, so ask the server.
    app.go('/settings?section=preferences')
    before = api_get('/profile/preferences')['subtitle_language']
    saved = []
    for _ in range(2):
        app.click("//label[.//span[normalize-space()='Vietnamese']]")
        app.click(by_text('Save Changes', 'button'))
        app.find(by_text('Save Changes', 'button'))
        time.sleep(1)
        saved.append(api_get('/profile/preferences')['subtitle_language'])
    langs = lambda v: set(filter(None, v.split(',')))
    if langs(saved[0]) != langs(before) ^ {'vi'} or langs(saved[1]) != langs(before):
        raise Fail(f'subtitle languages: {before!r}, then {saved}')
    return f'saved twice: {before!r} -> {saved[0]!r} -> {saved[1]!r}'


SCENARIOS = [d1_sign_in, d2_album, d3_play_flac, d4_lyrics, d5_next, d6_auto_advance, d7_playlist, d8_preferences]

if __name__ == '__main__':
    out, wanted = sys.argv[1], sys.argv[2:]
    app = App(out)
    try:
        for fn in SCENARIOS:
            if wanted and fn.__name__.split('_')[0] not in wanted:
                continue
            try:
                detail = fn(app)
            except (Fail, RuntimeError) as e:
                app.shot(fn.__name__ + '-fail')
                print(f'FAIL {fn.__name__}: {e}', flush=True)
                sys.exit(1)
            app.shot(fn.__name__)
            print(f'PASS {fn.__name__}: {detail}', flush=True)
    finally:
        app.quit()
