package prometheus_exporter

import (
	"github.com/Netcracker/qubership-mongodb-supplementary/pkg/utils"
	cUtils "github.com/Netcracker/qubership-nosqldb-operator-core/pkg/utils"
	"github.com/Netcracker/qubership-nosqldb-operator-core/pkg/types"
	v12 "k8s.io/api/apps/v1"
	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func PrometheusExporterDeploymentTemplate(namespace string, image string, nodeSelector map[string]string, serviceAccountName string,
	resources v1.ResourceRequirements, env []v1.EnvVar, securityContext *v1.PodSecurityContext, tolerations []v1.Toleration, prometheusExporterImagePullPolicy v1.PullPolicy,
	tls types.TLS, priorityClassName string) *v12.Deployment {
	var replicas int32 = 1
	allowPrivilegeEscalation := false
	dc := &v12.Deployment{
		ObjectMeta: metav1.ObjectMeta{
			Name:      utils.MongoPrometheusExporter,
			Namespace: namespace,
			Labels: map[string]string{
				utils.App:          utils.MongoCluster,
				utils.Microservice: utils.MongoPrometheusExporter,
				utils.Name:         utils.MongoPrometheusExporter,
			},
		},
		Spec: v12.DeploymentSpec{
			Selector: &metav1.LabelSelector{
				MatchLabels: map[string]string{
					utils.Name: utils.MongoPrometheusExporter,
				},
			},
			Replicas: &replicas,
			Template: v1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{
					Namespace: namespace,
					Labels: map[string]string{
						utils.Name: utils.MongoPrometheusExporter,
					},
				},
				Spec: v1.PodSpec{
					ServiceAccountName: serviceAccountName,
					SecurityContext:    securityContext,
					PriorityClassName:  priorityClassName,
					Tolerations:        tolerations,
					Containers: []v1.Container{
						v1.Container{
							Name:            utils.MongoPrometheusExporter,
							Image:           image,
							ImagePullPolicy: prometheusExporterImagePullPolicy,
							Command:         []string{"bash", "-c", "/opt/run.sh"},
							Env:             env,
							Resources:       resources,
							SecurityContext: &v1.SecurityContext{
								Capabilities: &v1.Capabilities{
									Drop: []v1.Capability{"ALL"},
								},
								AllowPrivilegeEscalation: &allowPrivilegeEscalation,
							},
						},
					},
					NodeSelector: nodeSelector,
				},
			},
		},
	}

	cUtils.TLSSpecUpdate(&dc.Spec.Template.Spec, utils.RootCertPath, tls)

	return dc
}
