import json, urllib.request, os, sys
tok = os.environ['GH_TOKEN']
def g(p):
    r = urllib.request.Request('https://api.github.com' + p, headers={'Authorization': 'Bearer ' + tok, 'User-Agent': 'x', 'Accept': 'application/vnd.github+json'})
    return json.load(urllib.request.urlopen(r, timeout=30))
c = g('/repos/hxr431023/md/git/commits/' + sys.argv[1])
print('remote_tree=' + c['tree']['sha'])
print('remote_parent=' + c['parents'][0]['sha'])
print('remote_msg=' + c['message'].splitlines()[0])
t = g('/repos/hxr431023/md/git/trees/' + c['tree']['sha'] + '?recursive=1')
paths = [x['path'] for x in t['tree']]
print('remote_files=' + str(len(paths)))
for p in ['go/internal/engine/engine.go', 'go/single/md.go', 'dist/HDLL/app/controller.dll']:
    print(p, p in paths)
