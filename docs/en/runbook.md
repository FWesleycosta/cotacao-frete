# Runbook

What to do when the portal alerts you that the service has a problem. Each alert in **Notifications** opens its section here. If a step didn't help, fix this page in the same PR as the postmortem.

## Has a problem

The alert arrives when Argo CD marks the service as `Degraded` for more than 2 minutes: some Pod doesn't start or doesn't become ready.

1. Open the service's **Overview**: it says what failed and whether a new version has just gone in.
2. In the **Operations › Kubernetes** tab, look at the Pods and the events. The common cases are in [Operations](operacao.md#quick-diagnosis).
3. If the problem started with the new version, roll back to the previous one in the **Delivery › CI/CD pipeline** tab and investigate later, with the service live.
4. In the **Operations › Logs** tab, look for the error in the Pod startup.

When it is back to normal, another alert arrives. If the problem affected someone, report the incident in the **Operations › Incidents** tab.

## Has too many errors

The alert arrives when the last hour and the last 5 minutes use up the availability target too fast (5xx responses or requests with no ready Pod).

1. Open the **Operations › Health** tab: see since when the errors have been rising and whether latency rose with them.
2. Compare with **Delivery › History**: a new version or a configuration change at the same time is the number one suspect. If that is the case, roll back the version in the **Delivery › CI/CD pipeline** tab.
3. In the **Operations › Logs** tab, filter the 5xx responses to find the route and the error.
4. If the service depends on a database or another API (**Dependencies** tab), check whether the problem is there.
5. If there aren't enough ready Pods, see the **Operations › Kubernetes** and **Operations › CPU and memory** tabs: memory at the limit takes the Pod down (`OOMKilled`).

When the last 5 minutes are back within the target, the all-clear alert arrives. Report the incident in the **Operations › Incidents** tab if anyone noticed.

## Contacts

- Owner team: the owner of this service in the catalog.
- Plataforma DevOps: for the cluster, the portal and the pipelines.
