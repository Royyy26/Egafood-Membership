"""Server pengembangan untuk build web aplikasi member (khusus lokal, bukan untuk produksi).

Menyajikan build/web dan meneruskan /api/* ke backend lokal, sehingga halaman dan API satu origin dan backend
tidak perlu CORS. Hanya mendengar di 127.0.0.1.

    python tool/serve_web.py [--port 18092] [--api http://127.0.0.1:18080]
"""
import argparse
import http.server
import os
import urllib.error
import urllib.request

ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), '..', 'build', 'web')
HOP = {'connection', 'keep-alive', 'transfer-encoding', 'upgrade', 'proxy-connection', 'te', 'trailer', 'host'}


class Handler(http.server.SimpleHTTPRequestHandler):
    api = ''

    def __init__(self, *a, **kw):
        super().__init__(*a, directory=ROOT, **kw)

    def _proxy(self):
        n = int(self.headers.get('Content-Length') or 0)
        body = self.rfile.read(n) if n else None
        req = urllib.request.Request(self.api + self.path, data=body, method=self.command)
        for k, v in self.headers.items():
            if k.lower() not in HOP:
                req.add_header(k, v)
        try:
            r = urllib.request.urlopen(req, timeout=60)
        except urllib.error.HTTPError as e:
            r = e
        except OSError:
            self.send_error(502, 'backend tidak bisa dihubungi')
            return
        data = r.read()
        self.send_response(r.status)
        for k, v in r.headers.items():
            if k.lower() not in HOP and k.lower() != 'content-length':
                self.send_header(k, v)
        self.send_header('Content-Length', str(len(data)))
        self.end_headers()
        self.wfile.write(data)

    def _route(self):
        if self.path.startswith('/api/'):
            return self._proxy()
        if self.command in ('GET', 'HEAD'):
            return super().do_GET() if self.command == 'GET' else super().do_HEAD()
        self.send_error(405)

    do_GET = do_HEAD = do_POST = do_PUT = do_PATCH = do_DELETE = _route

    def end_headers(self):
        if not self.path.startswith('/api/'):
            self.send_header('Cache-Control', 'no-store')
        super().end_headers()


def main():
    p = argparse.ArgumentParser()
    p.add_argument('--port', type=int, default=18092)
    p.add_argument('--api', default='http://127.0.0.1:18080')
    a = p.parse_args()
    Handler.api = a.api.rstrip('/')
    s = http.server.ThreadingHTTPServer(('127.0.0.1', a.port), Handler)
    print(f'aplikasi member (web dev): http://127.0.0.1:{a.port}  ->  API {Handler.api}', flush=True)
    s.serve_forever()


if __name__ == '__main__':
    main()
