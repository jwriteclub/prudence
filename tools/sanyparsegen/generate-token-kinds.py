# Copyright 2026 Christopher O'Connell
# SPDX-License-Identifier: Apache-2.0
"""Regenerate or check the pinned SANY token-kind source and test."""
import argparse, hashlib, json, pathlib, re, subprocess
parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument("constants", type=pathlib.Path)
parser.add_argument("output_dir", type=pathlib.Path)
parser.add_argument("--check", action="store_true")
parser.add_argument("--fixture-test", action="store_true", help="include the historical jigo oracle test")
args = parser.parse_args()
src=args.constants.read_bytes()
pin='f3d561b178fc0f6230d116f736c3afc155cab9fe2009cbb207105f59835c5f34'
def require(condition, message):
 if not condition:
  raise SystemExit(message)

def unique_object(pairs):
 result = {}
 for key, value in pairs:
  require(key not in result, 'duplicate JSON alias key: ' + key)
  result[key] = value
 return result

require(hashlib.sha256(src).hexdigest()==pin, 'pinned token constants SHA-256 mismatch')
s=src.decode('utf-8')
require('  int DEFAULT = 0;' in s, 'missing lexical-state boundary')
head,states=s.split('  int DEFAULT = 0;',1)
require('  int SPEC = 2;' in states and 'String[] tokenImage' in states, 'invalid lexical-state declarations')
pairs=re.findall(r'^  int ([A-Za-z_$][A-Za-z0-9_$]*) = ([0-9]+);$',head,re.M)
require(bool(pairs) and len({n for n,v in pairs})==len(pairs) and len({int(v) for n,v in pairs})==len(pairs), 'missing or duplicate token declarations')
require(all(re.fullmatch(r'[A-Za-z_][A-Za-z0-9_]*',n) for n,v in pairs), 'invalid Go token name')
values={int(v):n for n,v in pairs}
aliases=json.loads(pathlib.Path(__file__).with_name('token_aliases.json').read_text(), object_pairs_hook=unique_object)
require(isinstance(aliases, dict) and len(aliases)==49, 'expected 49 token aliases in a JSON object')
require(all(isinstance(n, str) and isinstance(v, str) and re.fullmatch(r'token[A-Za-z0-9_]+',n) and v in dict(pairs) for n,v in aliases.items()), 'invalid token alias name or target')
header='''// Copyright 2026 Christopher O'Connell
// SPDX-License-Identifier: Apache-2.0
// Derived from TLAplusParserConstants.java, Copyright (c) 2003 Compaq
// Corporation, distributed under the MIT license; see NOTICE.
// Source SHA-256: '''+pin+'''
// Token declarations only; lexical-state constants are excluded.
package generated

const (
'''
body=''.join('\tsanyTok_'+name+' = '+value+'\n' for name,value in pairs)
body+='\n'+''.join('\t'+name+' = sanyTok_'+target+'\n' for name,target in aliases.items())
output=header+body+')\n'
test='''// Copyright 2026 Christopher O'Connell
// SPDX-License-Identifier: Apache-2.0
package generated

import (
 "crypto/sha256"
 "encoding/hex"
 "os"
 "regexp"
 "strconv"
 "strings"
 "testing"
)

func TestCompleteSANYTokenKinds(t *testing.T) {
 source,err:=os.ReadFile("../../external/tlaplus/src/tla2sany/parser/TLAplusParserConstants.java");if err!=nil {t.Fatal(err)}
 h:=sha256.Sum256(source);if hex.EncodeToString(h[:])!="'''+pin+'''" {t.Fatal("pinned token constants drift")}
 parts:=strings.SplitN(string(source),"  int DEFAULT = 0;",2);if len(parts)!=2 {t.Fatal("missing lexical-state boundary")}
 rx:=regexp.MustCompile(`(?m)^  int ([A-Za-z_$][A-Za-z0-9_$]*) = ([0-9]+);$`)
 matches:=rx.FindAllStringSubmatch(parts[0],-1)
 want:=map[string]int{
'''
test+=''.join('\t\t"'+n+'": sanyTok_'+n+',\n' for n,v in pairs)
test+=''' }
 if len(matches)!=len(want) {t.Fatalf("source has %d tokens; map has %d",len(matches),len(want))}
 seen:=map[string]bool{}
 for _,m:=range matches { n,err:=strconv.Atoi(m[2]);if err!=nil {t.Fatal(err)};v,ok:=want[m[1]];if !ok||seen[m[1]]||v!=n {t.Fatalf("mismatch %s=%d mapped %d present %t",m[1],n,v,ok)};seen[m[1]]=true }
}
'''
test+='\nfunc TestSANYTokenAliases(t *testing.T) {\n'
test+=''.join('\tif '+n+' != sanyTok_'+v+' { t.Error("alias '+n+' drift") }\n' for n,v in aliases.items())
test+='}\n'
files = [('token_kinds.go', output)]
if args.fixture_test: files.append(('token_kinds_test.go', test))
for path,content in files:
 formatted=subprocess.run(['gofmt'],input=content,text=True,capture_output=True,check=True).stdout
 file=args.output_dir / path
 if args.check:
  if file.read_text()!=formatted:raise SystemExit('stale generated token file: '+path)
 else:file.write_text(formatted)
print('token names',len(pairs),'aliases',len(aliases),'highest ordinal',max(values))
