# Generating the types

This document describes how a VMware engineer can generate the vim types from internal builds:

## Requirements

* Docker or Podman

## Inputs

Stage the vSphere SDK files in `./gen/sdk`. They come from two build targets, `tera-vimbase` and `tera-vcf-sdk`.
Use a release build of each, from the same release branch:

1. The public files of `wsdl.zip`, without the `internal*` files. From `tera-vimbase`: `publish/wsdl.zip`.
2. `eam-types.xsd` and `eam-messagetypes.xsd`. From `tera-vcf-sdk`:
   `publish/specifications/vsphere/wsdl/eam/`.
3. `vi-json.yaml`, once per namespace, as `vim.yaml`, `pbm.yaml`, `sms.yaml`, `vslm.yaml` and `eam.yaml`. From
   `tera-vcf-sdk`: `publish/specifications/vsphere/openapi/vi-json/vi-json.yaml`.

Set `VIM_VERSION` in `gen.sh`.

## Steps

1. Open a terminal window.
2. Run `make generate-types`.

    ---

    :warning: **Please note**

    This can take a while the first time because it has to build the image used to generate the types.

    ---

## Generator rules

`overrides.yaml` holds rules that the generator applies on top of the WSDL output, keyed by Go package:

* `fields`: the Go type and the `xml`/`json` struct tags of a field. The `vim` struct tag still comes from the inputs.
* `optionality`: `required` overrides the WSDL's `minOccurs="0"` for a field that the bindings ship as a value
  type.
* `extra_fields`: struct fields that the inputs do not contain. `import` names a package that the declaration
  refers to.
* `extra_enum_values`: enum values that the inputs do not contain.

Generation fails if a rule no longer changes the output, if an extra field is also generated in its struct, or if
`overrides.yaml` names an unknown package or section.
