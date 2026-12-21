# Kubernetes precision: 50 verdicts on what the report hides (2026-12-21, plan A9.6)

A clone report is only as good as what it leaves out. On the kubernetes tree a
run finds 2,016 clone groups and shows 657; the other 1,359 are hidden, 340 as
idiomatic boilerplate and 1,019 by the test-file threshold. This ledger judges
50 of the hidden groups against their source: 20 boilerplate groups, 20
filtered groups, and 10 of the large filtered groups.

**Verdicts of 2026-12-21. The owner was not present; revisit on the owner's word.**

## The run

| Item   | Value                                                                                                            |
| ------ | ---------------------------------------------------------------------------------------------------------------- |
| Tree   | kubernetes `b63bb470f728d1215ebf2aa9c11c91ca3cdcd210`, 9,603 Go files, 40 modules                                |
| Binary | `v0.10.1-0.20261221150712-f90b9f6e91dd-f90b9f6`                                                                  |
| Flags  | `--sort total-tokens --suggest-generics --type-aware --timing --type-load-workers 8 --show-suppressed --explain` |
| Footer | `Detected 2016 clone groups, 657 shown (340 non-actionable, 1019 filtered suppressed)`                           |
| Report | 10,683 lines with every group's explanation line and location                                                    |

## How the groups were chosen

The report does not mark the filtered groups, so the full report was joined
with the eight-worker sweep run of the same tree (`w8.out`), which lists only
the shown groups. A group absent there is a filtered one; the join reproduces
the footer exactly (340 + 657 + 1,019 = 2,016). Groups were sorted by their
first member's location and every k-th was taken, so the sample is even and
the same on every run; the boilerplate sample is spread over its eight pattern
labels in proportion to their size. The source lines of every member were read
from the checkout before the verdict.

## What the population looks like

| Class            | Count | Breakdown                                                                                                                                                                        |
| ---------------- | ----- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Non-actionable   | 340   | property-parameterizable 247, test-scaffolding 33, property-roi 24, property-control-flow 24, test-preamble 5, table-driven-test 3, error-guard-fallthrough 3, assertion-chain 1 |
| Shown            | 657   | 555 without a test file, 100 in test files only, 2 mixed                                                                                                                         |
| Filtered         | 1,019 | every one lies only in test files and has fewer than 30 tokens: 5 tokens 314, 6 198, 7 152, 8 109, 9 74, 10 56, 11 40, 12 30, 13 28, 14 18                                       |
| Filtered by size | 1,019 | largest member under 15 lines 521, 15 to 29 lines 365, 30 to 59 lines 116, 60 lines and more 17; 12,030 lines sit in the 133 groups of 30 lines and more                         |

## A. Twenty non-actionable groups

| #  | Pattern                  | Group (largest member)                                                                                                                                             | Verdict    | Reason                                                                                                                                                               |
| -- | ------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ---------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 1  | property-parameterizable | `cmd/kubeadm/app/apis/kubeadm/v1/register.go:26-55` and `v1beta4` (30 lines)                                                                                       | right      | Scheme registration that every API version package must carry; only the version literal differs                                                                      |
| 2  | property-parameterizable | `pkg/controller/util/protectionutil/utils_test.go:110-127`, `:195-212`                                                                                             | right      | Test setup of two tests in one file                                                                                                                                  |
| 3  | property-parameterizable | `pkg/kubelet/kuberuntime/kuberuntime_manager_test.go:3489-3498`, `:4754-4763`                                                                                      | right      | Local resource declarations that differ in value                                                                                                                     |
| 4  | property-parameterizable | `plugin/pkg/admission/imagepolicy/certs_test.go:24-157` and two `webhook` test files (134 lines, 3 members)                                                        | defensible | A certificate fixture of 134 lines pasted into three test files: real data duplication, hidden from a default report with good reason, wanted by a test-data cleanup |
| 5  | property-parameterizable | `staging/src/k8s.io/apiserver/pkg/admission/plugin/resourcequota/apis/resourcequota/v1/register.go:25-45` and `sample-apiserver/.../register.go`                   | right      | Scheme registration again                                                                                                                                            |
| 6  | property-parameterizable | `staging/src/k8s.io/apiserver/pkg/storage/cacher/store/watch_cache_storage_test.go:443-449`, `:525-531`                                                            | right      | Assertion sequence inside one test                                                                                                                                   |
| 7  | property-parameterizable | `staging/src/k8s.io/endpointslice/metrics/cache_test.go:32-39`, `:62-69`                                                                                           | right      | Test setup                                                                                                                                                           |
| 8  | property-parameterizable | `staging/src/k8s.io/metrics/pkg/apis/metrics/v1/register.go:26-52` and `v1beta1`                                                                                   | right      | Scheme registration again                                                                                                                                            |
| 9  | property-parameterizable | `test/integration/dra/node_allocatable_resources.go:176-199`, `:605-628`                                                                                           | right      | Arrange block with a device table                                                                                                                                    |
| 10 | test-scaffolding         | `cmd/kubeadm/app/cmd/init_test.go:78-90` and `reset_test.go:53-65`                                                                                                 | right      | Temporary directory and config file setup                                                                                                                            |
| 11 | test-scaffolding         | `staging/src/k8s.io/client-go/util/certificate/certificate_store_test.go:125-135`, `:362-372`                                                                      | right      | Temporary directory setup                                                                                                                                            |
| 12 | test-scaffolding         | `staging/src/k8s.io/kubectl/pkg/cmd/config/current_context_test.go:60-72` and `get_contexts_test.go:148-160`                                                       | right      | Fake kubeconfig file setup                                                                                                                                           |
| 13 | property-roi             | `cmd/kube-controller-manager/app/controllermanager_test.go:365-389` and `staging/src/k8s.io/cloud-provider/app/controllermanager_test.go:239-263`                  | defensible | One leader-elector helper copied verbatim into a second package's test; a test in another package cannot import it, so hiding is defensible, but it is a real copy   |
| 14 | property-roi             | `staging/src/k8s.io/apiserver/pkg/admission/plugin/policy/validating/admission_test.go:1252-1271`, `:1294-1313`                                                    | right      | Arrange block of two tests in one file                                                                                                                               |
| 15 | property-control-flow    | `pkg/controller/cronjob/cronjob_controllerv2.go:369-383` and `pkg/controller/deployment/deployment_scheduling_manager.go:69-81`                                    | right      | The controller delete-handler shape (tombstone unwrap, controller reference, enqueue) that every controller carries                                                  |
| 16 | property-control-flow    | `staging/src/k8s.io/apimachinery/pkg/util/net/util_test.go:114-131` and `staging/src/k8s.io/client-go/rest/connection_test.go:47-64`                               | defensible | An 18-line connection handler copied verbatim between two modules' test files; real, not shareable                                                                   |
| 17 | test-preamble            | `pkg/volume/util/operationexecutor/operation_executor_test.go:83-89`, `:110-116`, `:492-498`                                                                       | right      | `t.Parallel()` and arrange preamble                                                                                                                                  |
| 18 | table-driven-test        | `plugin/pkg/admission/certificates/approval/admission_test.go:115-167` and `signing/admission_test.go:190-242`                                                     | right      | Table-driven body that builds a different plugin type in each package                                                                                                |
| 19 | error-guard-fallthrough  | `staging/src/k8s.io/apimachinery/pkg/apis/meta/v1/unstructured/unstructured.go:146-152` and `staging/src/k8s.io/apimachinery/pkg/runtime/testing/types.go:305-311` | right      | A copy method in the generated style                                                                                                                                 |
| 20 | assertion-chain          | `staging/src/k8s.io/component-base/compatibility/registry_test.go:441-460`, `:471-490`                                                                             | right      | Setup and assertions of two tests in one file                                                                                                                        |

Result: 17 of 20 are suppressed for a reason a maintainer would give, and none
of them is production logic that should have been shown. The three marked
defensible are verbatim copies in test files: hidden with good reason, but the
kind of copy a test cleanup looks for. Five of the 20 are production code
(groups 1, 5, 8, 15 and 19): boilerplate that a convention requires, all rightly hidden.

## B. Twenty filtered groups

All twenty lie only in test files and have 5 to 14 tokens, under the
test-file threshold of 30.

| #  | Tokens | Lines | Group                                                                                                                                             | Verdict    | Reason                                                          |
| -- | ------ | ----- | ------------------------------------------------------------------------------------------------------------------------------------------------- | ---------- | --------------------------------------------------------------- |
| 1  | 8      | 17    | `cluster/gce/gci/configure_helper_test.go:162-178` and `pkg/kubelet/certificate/bootstrap/bootstrap_test.go:45-61`                                | defensible | A `copyFile` helper written twice                               |
| 2  | 7      | 15    | `pkg/controller/bootstrap/bootstrapsigner_test.go:85-99`, `:127-141`                                                                              | right      | Arrange and act of two tests                                    |
| 3  | 6      | 55    | `pkg/controller/garbagecollector/garbagecollector_test.go:146-200` and `pkg/controller/resourcequota/resource_quota_controller_test.go:1269-1323` | defensible | A 55-line fake client copied between two controllers' tests     |
| 4  | 12     | 21    | `pkg/controller/volume/attachdetach/cache/actual_state_of_world_test.go:568-588`, `:682-699`                                                      | right      | Arrange block                                                   |
| 5  | 10     | 19    | `pkg/kubelet/cm/memorymanager/state/state_checkpoint_test.go:707-725`, `:776-794`                                                                 | right      | Checkpoint setup                                                |
| 6  | 7      | 8     | `pkg/kubelet/server/server_test.go:1509-1516`, `:1770-1777`                                                                                       | right      | Test preamble                                                   |
| 7  | 6      | 12    | `pkg/proxy/runner/bounded_frequency_runner_test.go:105-116`, `:149-160`                                                                           | right      | Clock-stepping sequence inside one test                         |
| 8  | 5      | 12    | `pkg/registry/core/persistentvolume/storage/storage_test.go:41-52` and two sibling storage tests (3 members)                                      | right      | Storage setup                                                   |
| 9  | 5      | 5     | `pkg/scheduler/backend/queue/scheduling_queue_test.go:3532-3536`, `:3586-3590`                                                                    | right      | Five-line queue setup                                           |
| 10 | 8      | 22    | `pkg/volume/iscsi/iscsi_util_test.go:285-306`, `:336-357`                                                                                         | right      | Plugin setup                                                    |
| 11 | 6      | 14    | `plugin/pkg/admission/serviceaccount/admission_test.go:675-688`, `:914-927`                                                                       | right      | Admission setup                                                 |
| 12 | 7      | 26    | `staging/src/k8s.io/apimachinery/pkg/runtime/serializer/json/json_test.go:913-938` and `protobuf/protobuf_test.go:46-71`                          | defensible | A 26-line fake type copied between two serializer test packages |
| 13 | 5      | 17    | `staging/src/k8s.io/apiserver/pkg/admission/testing/celtest/parse_numbers_test.go:92-108`, `:128-144`                                             | right      | Two calls with a YAML fixture                                   |
| 14 | 8      | 15    | `staging/src/k8s.io/apiserver/pkg/server/filters/timeout_test.go:300-314`, `:360-374`                                                             | right      | Request setup                                                   |
| 15 | 6      | 8     | `staging/src/k8s.io/client-go/discovery/cached/disk/cached_discovery_test.go:49-56`, `:94-101`                                                    | right      | Test preamble                                                   |
| 16 | 10     | 21    | `staging/src/k8s.io/client-go/tools/remotecommand/websocket_test.go:73-93`, `:303-323`                                                            | right      | Executor setup                                                  |
| 17 | 14     | 28    | `staging/src/k8s.io/kube-aggregator/pkg/controllers/openapiv3/aggregator/aggregator_test.go:151-178`, `:244-271`                                  | right      | Aggregator setup                                                |
| 18 | 5      | 13    | `staging/src/k8s.io/kubectl/pkg/cmd/util/factory_client_access_test.go:104-116`, `:131-143`                                                       | right      | Fake discovery setup                                            |
| 19 | 6      | 50    | `test/integration/apiserver/apply/apply_test.go:1853-1902`, `:2174-2223`                                                                          | defensible | A 50-line test body repeated with another JSON document         |
| 20 | 8      | 13    | `test/integration/endpointslice/endpointslice_test.go:45-57`, `:309-321` and `test/integration/service/service_test.go:365-377`                   | right      | Test server setup                                               |

Result: 16 of 20 are small test setup that nobody wants in a default report.
The four marked defensible are copies of 26 lines or more.

## C. Ten of the 133 large filtered groups

| #  | Lines    | Group                                                                                                                                                                | What it is                            |
| -- | -------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------- |
| 1  | 37, 35   | `hack/tools/golangci-lint/sorted/pkg/sorted_test.go:190-226`, `:488-522`                                                                                             | Go source strings used as test data   |
| 2  | 30, 29   | `pkg/controller/statefulset/stateful_set_control_test.go:3654-3683`, `:3688-3716`                                                                                    | A fake's method written twice         |
| 3  | 40, 35   | `pkg/kubelet/volumemanager/cache/desired_state_of_world_test.go:44-83`, `:362-396`                                                                                   | Arrange block, identical              |
| 4  | 30, 30   | `pkg/registry/apps/replicaset/storage/storage_test.go:308-337` and `statefulset/storage/storage_test.go:272-301`                                                     | Scale test body in two registries     |
| 5  | 39, 39   | `pkg/volume/util/nestedpendingoperations/nestedpendingoperations_test.go:384-422`, `:428-466`                                                                        | Test body, identical                  |
| 6  | 34, 34   | `staging/src/k8s.io/apimachinery/pkg/util/managedfields/internal/managedfieldsupdater_test.go:78-111`, `:160-193`                                                    | Test body with a JSON document        |
| 7  | 108, 108 | `staging/src/k8s.io/apiserver/pkg/util/webhook/certs_test.go:90-197` and `staging/src/k8s.io/apiserver/pkg/util/x509metrics/server_cert_deprecations_test.go:59-166` | A certificate block copied verbatim   |
| 8  | 41, 40   | `staging/src/k8s.io/kubectl/pkg/cmd/get/get_test.go:2165-2205`, `:2844-2883`                                                                                         | Watch test setup with a fake client   |
| 9  | 47, 75   | `test/integration/apiserver/apply/apply_test.go:639-685`, `:4145-4219`                                                                                               | Apply scenario with a JSON document   |
| 10 | 36, 36   | `test/integration/apiserver/discovery/discovery_test.go:250-285` and `openapi/openapi_apiservice_test.go:219-254`                                                    | A registration helper copied verbatim |

Result: all ten are test code (fixtures, fakes, arrange blocks, test bodies).
None belongs in a default report; several are what a test cleanup looks for.

## Findings

1. **The default report hides no production logic in this sample.** Of 50
   hidden groups, 0 is production code that should have been shown. 33 are
   boilerplate or small test setup; 17 are real copies inside test files.
2. **The reason line of the property labels was advice, not a reason.** Before
   2026-12-21, 299 of the 340 non-actionable groups printed a recommendation
   ("Consider extracting to shared test utility") as the stated reason for
   hiding them, because the four property labels had no entry in the reason
   table. Fixed on 2026-12-21: each property label now states the property
   that failed (`printer/actionability/clone_classify.go`).
3. **The test-file threshold counts tokens, not lines.** It hides 133 groups
   whose largest member has 30 lines or more (12,030 lines), among them a
   certificate block of 108 lines and a fake client of 55 lines, each of which
   passes as 5 or 6 tokens. No flag combination surfaces them without also
   hiding short production clones: `--min-lines` applies to every file. An
   open question for the owner: whether test files should have a line floor
   in place of, or beside, the token threshold. Showing the 133 would grow the
   report from 657 to 790 groups.

## Evidence

- `/home/lars/.cache/art-dupl-a9/precision.out` (the full report), `precision.err` (the timing report)
- `/home/lars/.cache/art-dupl-a9/join_precision.py` (the join and the sampling)
- `/home/lars/.cache/art-dupl-a9/precision-sample.txt`, `precision-sample-large-hidden.txt` (the sampled groups with their source)
- `/home/lars/.cache/art-dupl-corpus/runs/kubernetes@b63bb470/w8.out` (the shown groups)
- The scale and cost of the run: [kubernetes-2026-12.md](kubernetes-2026-12.md)
