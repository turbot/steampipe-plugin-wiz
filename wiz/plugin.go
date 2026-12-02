package wiz

import (
	"context"

	"github.com/turbot/steampipe-plugin-sdk/v6/plugin"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin/transform"
	"github.com/turbot/steampipe-plugin-wiz/errors"
)

const pluginName = "steampipe-plugin-wiz"

// Plugin creates this (wiz) plugin
func Plugin(ctx context.Context) *plugin.Plugin {
	p := &plugin.Plugin{
		Name: pluginName,
		ConnectionConfigSchema: &plugin.ConnectionConfigSchema{
			NewInstance: ConfigInstance,
		},
		DefaultGetConfig: &plugin.GetConfig{
			IgnoreConfig: &plugin.IgnoreConfig{
				ShouldIgnoreErrorFunc: func(_ context.Context, _ *plugin.QueryData, _ *plugin.HydrateData, err error) bool {
					return errors.NotFoundError(err)
				},
			},
		},
		DefaultTransform: transform.FromCamel().NullIfZero(),
		TableMap: map[string]*plugin.Table{
			"wiz_cloud_config_rule":           tableWizCloudConfigRule(ctx),
			"wiz_cloud_configuration_finding": tableWizCloudConfigurationFinding(ctx),
			"wiz_control":                     tableWizControl(ctx),
			"wiz_issue":                       tableWizIssue(ctx),
			"wiz_kubernetes_cluster":          tableWizKubernetesCluster(ctx),
			"wiz_project":                     tableWizProject(ctx),
			"wiz_sbom_resource":               tableWizSBOMResource(ctx),
			"wiz_security_category":           tableWizSecurityCategory(ctx),
			"wiz_security_framework":          tableWizSecurityFramework(ctx),
			"wiz_service_account":             tableWizServiceAccount(ctx),
			"wiz_subscription":                tableWizSubscription(ctx),
			"wiz_user":                        tableWizUser(ctx),
			"wiz_user_role":                   tableWizUserRole(ctx),
			"wiz_vulnerability_finding":       tableWizVulnerabilityFinding(ctx),
		},
	}
	return p
}
