# kagent 1.x에서 Ratatosk 사용하기

[English](README.md) · [한국어](README.ko.md) · [日本語](README.ja.md)

이 매니페스트는 kagent 1.x(1.0 정식 출시 전, API `api.kagent.dev/v1alpha3`)용입니다. kagent 0.x를 사용한다면 [`../0.x/`](../0.x/README.ko.md)를 참고합니다. 서버와 에이전트의 동작 방식은 [`../README.ko.md`](../README.ko.md)에서 확인할 수 있습니다.

## 시작 전에: Harness

kagent 1.x는 모든 Agent를 **Harness** 위에서 실행합니다. Harness는 에이전트를 실행할 런타임, 실행 대상 Agent Substrate WorkerPool, 스냅샷 저장 위치를 정의합니다. kagent 설치 방법에 따라 클러스터에 Harness가 이미 있을 수도 있고 없을 수도 있습니다. 예제 에이전트는 Harness 이름을 참조하므로 먼저 확인합니다.

```bash
kubectl get harnesses.api.kagent.dev -n kagent
```

목록이 비어 있으면 kagent 공식 문서의 [Agent harness](https://kagent.dev/docs/kagent/1.x/agents/agent-harness/) 안내에 따라 하나 생성합니다. 이 에이전트에는 kagent 런타임을 사용합니다.

```yaml
apiVersion: api.kagent.dev/v1alpha3
kind: Harness
metadata:
  name: kagent
  namespace: kagent
spec:
  kagent: {}
  substrate:
    workerPoolRef:
      name: kagent-default        # `kagent install`이 만드는 WorkerPool
    snapshotPolicy:
      location: s3://<bucket>/kagent/
```

kagent 런타임을 권장하는 이유는 매니페스트에 지정한 읽기 전용 클러스터 도구 두 개만 에이전트에 노출하기 때문입니다. Claude Harness(`spec.claude`)는 도구 허용 목록을 강제하지 못하고 kagent 도구 서버의 전체 도구를 노출하며, 여기에는 `k8s_apply_manifest`, `k8s_delete_resource` 같은 쓰기 도구도 포함됩니다. 그래도 Claude Harness를 사용한다면 먼저 도구 서버를 읽기 전용으로 구성합니다. 자세한 방법은 [설치 가이드](../../../docs/install.ko.md#kagent-1x)의 읽기 전용 설정 절을 참고합니다.

## 설치

```bash
BASE=https://raw.githubusercontent.com/basphere/ratatosk-mcp/main/examples/kagent
kubectl apply -f $BASE/ratatosk-deploy.yaml                # Deployment + Service (RBAC 불필요)
kubectl apply -f $BASE/1.x/ratatosk-remote-mcpserver.yaml  # kagent에 등록
curl -fsSLO $BASE/1.x/ratatosk-agent.yaml                  # 선택: 예제 에이전트 ratatosk-agent
# spec.harnessRef.name(자리표시자 your-harness)을 사용할 Harness 이름으로 바꾼 뒤:
kubectl apply -f ratatosk-agent.yaml
```

매니페스트에는 `namespace: kagent`가 지정되어 있으며, Harness는 Agent와 같은 네임스페이스에 있어야 합니다. kagent가 다른 네임스페이스에 설치되어 있다면 세 파일의 `namespace:`와 `RemoteMCPServer` URL 안의 네임스페이스를 함께 수정합니다.

`RemoteMCPServer` URL이 Service의 전체 도메인 이름(`ratatosk-mcp.kagent.svc.cluster.local`)을 사용하는 것은 의도된 구성입니다. kagent 1.x 에이전트는 egress 정책에 적힌 호스트 이름만 해석하는 샌드박스에서 실행되므로, `ratatosk-mcp` 같은 짧은 이름은 그 안에서 해석되지 않습니다. 클러스터 DNS 도메인이 `cluster.local`이 아니라면 환경에 맞게 수정합니다.

## 확인

```bash
kubectl describe agents.api.kagent.dev ratatosk-agent -n kagent
```

리소스 이름은 전체 형식으로 지정합니다. 클러스터에 kagent 0.x CRD가 남아 있으면 `kubectl get agent`가 0.x 리소스를 대신 반환할 수 있습니다. Harness 이름이 잘못된 경우 Agent의 `conditions`에 표시됩니다. 에이전트 정의를 수정하면 새 리비전이 준비되므로, 변경 사항을 반영해 사용하려면 새 세션을 엽니다.
