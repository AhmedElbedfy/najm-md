# third_party

`majarra-core/` is an exact copy of [AhmedElbedfy/majarra-core](https://github.com/AhmedElbedfy/majarra-core) v0.3.0, commit `d1137cb2fbf1b663c1e0a9d52c529b9e722c9b4a`. `go.mod` points at it with a `replace` line.

It is here because majarra-core is private, and Najm's CI has no access to other private repos. A copy needs no extra token.

**Never edit it here.** Change majarra-core first, then take the new copy:

```bash
git rm -rq third_party/majarra-core && rm -rf third_party/majarra-core
git fetch https://github.com/AhmedElbedfy/majarra-core <commit>
git read-tree --prefix=third_party/majarra-core/ -u FETCH_HEAD
git rev-parse 'FETCH_HEAD^{tree}' > third_party/majarra-core.tree
```

Then update the version and commit above. `scripts/core-copy.sh` (run by CI) fails if the copy differs from `majarra-core.tree`, the git tree ID of the original commit.

Once majarra-core is public with a version tag, delete this folder and the `replace` line.
