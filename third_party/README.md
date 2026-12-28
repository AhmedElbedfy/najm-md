# third_party

`majarra-core/` is an exact copy of [AhmedElbedfy/majarra-core](https://github.com/AhmedElbedfy/majarra-core) v0.5.0, commit `aa0f9e26469bf3a096a8ce4801f098984f3eb681`. `go.mod` points at it with a `replace` line.

It is here because majarra-core is private, and Najm's CI has no access to other private repos. A copy needs no extra token.

**License:** majarra-core is by Ahmed Khaled, like Najm. This copy is under the same license as Najm, the [GNU General Public License, version 3](../LICENSE). Its own README says "not chosen yet" because that repo has no license of its own yet.

**Never edit it here.** Change majarra-core first, then take the new copy:

```bash
git rm -rq third_party/majarra-core && rm -rf third_party/majarra-core
git fetch https://github.com/AhmedElbedfy/majarra-core <commit>
git read-tree --prefix=third_party/majarra-core/ -u FETCH_HEAD
git rev-parse 'FETCH_HEAD^{tree}' > third_party/majarra-core.tree
```

Then update the version and commit above. `scripts/core-copy.sh` (run by CI) fails if the copy differs from `majarra-core.tree`, the git tree ID of the original commit.

Once majarra-core is public with a version tag, delete this folder and the `replace` line.
