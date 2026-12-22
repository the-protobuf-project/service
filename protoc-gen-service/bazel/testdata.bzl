"""Rules for the tests of protoc-gen-service only.

testdata_links puts the service.v1 protos where the test cases expect them,
and kiln at _tools/kiln. Needs --allow_unresolved_symlinks (see .bazelrc).
"""

def _testdata_links_impl(ctx):
    pkg = ctx.label.package
    links = {}
    symlinks = []

    # Each case's proto/service is a symlink to protobuf/service in the source
    # tree, which Bazel skips (REPO.bazel). Recreate it as a symlink in the
    # runfiles, to the files of //protobuf/service/v1 that are there too: the
    # tests' walks of a case's proto directory do not follow a symlink, and
    # would read a directory of file links (as runfiles are) as files to
    # generate.
    for d in ctx.attr.dirs:
        depth = len((pkg + "/" + d).split("/"))
        link = ctx.actions.declare_symlink(d + "/service")
        ctx.actions.symlink(output = link, target_path = "../" * depth + "protobuf/service")
        symlinks.append(link)
    for f, name in ctx.attr.tools.items():
        exe = f[DefaultInfo].files_to_run.executable or f.files.to_list()[0]
        links["{}/_tools/{}".format(pkg, name)] = exe
    runfiles = ctx.runfiles(files = ctx.files.service + symlinks, symlinks = links)
    for f in ctx.attr.tools:
        runfiles = runfiles.merge(f[DefaultInfo].default_runfiles)
    return [DefaultInfo(runfiles = runfiles)]

testdata_links = rule(
    implementation = _testdata_links_impl,
    doc = "Runfiles: the service.v1 protos at protobuf/service/v1, a symlink DIR/service to them for each of dirs, and each tool at _tools/NAME.",
    attrs = {
        "dirs": attr.string_list(),
        "service": attr.label_list(allow_files = [".proto"]),
        "tools": attr.label_keyed_string_dict(allow_files = True, cfg = "target"),
    },
)
