package awsdevopsagent

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsdevopsagent/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// The `AWS::DevOpsAgent::Association` resource specifies an association between an Agent Space and a service, defining how the Agent Space interacts with external services like GitHub, Slack, AWS accounts, and others.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//   import cdk "github.com/aws/aws-cdk-go/awscdk"
//
//   var mergeStrategy IMergeStrategy
//   var resourceMetadata interface{}
//
//   cfnAssociationPropsMixin := awscdkcfnpropertymixins.Aws_devopsagent.NewCfnAssociationPropsMixin(&CfnAssociationMixinProps{
//   	AgentSpaceId: jsii.String("agentSpaceId"),
//   	Capabilities: &CapabilitiesProperty{
//   		CodeChangeRiskAnalysis: &CapabilityConfigurationProperty{
//   			Enabled: jsii.Boolean(false),
//   			TriggerFilterGroups: &[]interface{}{
//   				&TriggerFilterGroupProperty{
//   					Events: &[]*string{
//   						jsii.String("events"),
//   					},
//   					TargetBranches: &PatternFilterProperty{
//   						Patterns: &[]*string{
//   							jsii.String("patterns"),
//   						},
//   					},
//   				},
//   			},
//   		},
//   		CodeChangeRiskAnalysisAutomatedTesting: &AutomatedTestingCapabilityConfigurationProperty{
//   			Enabled: jsii.Boolean(false),
//   		},
//   	},
//   	Configuration: &ServiceConfigurationProperty{
//   		Aws: &AWSConfigurationProperty{
//   			AccountId: jsii.String("accountId"),
//   			AccountType: jsii.String("accountType"),
//   			AgentElevatedRoleArn: jsii.String("agentElevatedRoleArn"),
//   			AssumableRoleArn: jsii.String("assumableRoleArn"),
//   			Resources: &[]interface{}{
//   				&AWSResourceProperty{
//   					ResourceArn: jsii.String("resourceArn"),
//   					ResourceMetadata: resourceMetadata,
//   					ResourceType: jsii.String("resourceType"),
//   				},
//   			},
//   			Tags: &[]KeyValuePairProperty{
//   				&KeyValuePairProperty{
//   					Key: jsii.String("key"),
//   					Value: jsii.String("value"),
//   				},
//   			},
//   		},
//   		Azure: &AzureConfigurationProperty{
//   			SubscriptionId: jsii.String("subscriptionId"),
//   		},
//   		Dynatrace: &DynatraceConfigurationProperty{
//   			EnableWebhookUpdates: jsii.Boolean(false),
//   			EnvId: jsii.String("envId"),
//   			Resources: &[]*string{
//   				jsii.String("resources"),
//   			},
//   		},
//   		EventChannel: &EventChannelConfigurationProperty{
//   			EnableWebhookUpdates: jsii.Boolean(false),
//   		},
//   		GitHub: &GitHubConfigurationProperty{
//   			Owner: jsii.String("owner"),
//   			OwnerType: jsii.String("ownerType"),
//   			ReleaseManagementAssociationId: jsii.String("releaseManagementAssociationId"),
//   			RepoId: jsii.String("repoId"),
//   			RepoName: jsii.String("repoName"),
//   		},
//   		GitLab: &GitLabConfigurationProperty{
//   			EnableWebhookUpdates: jsii.Boolean(false),
//   			InstanceIdentifier: jsii.String("instanceIdentifier"),
//   			ProjectId: jsii.String("projectId"),
//   			ProjectPath: jsii.String("projectPath"),
//   			ReleaseManagementAssociationId: jsii.String("releaseManagementAssociationId"),
//   		},
//   		McpServer: &MCPServerConfigurationProperty{
//   			Description: jsii.String("description"),
//   			EnableWebhookUpdates: jsii.Boolean(false),
//   			Endpoint: jsii.String("endpoint"),
//   			Name: jsii.String("name"),
//   			Tools: &[]*string{
//   				jsii.String("tools"),
//   			},
//   		},
//   		McpServerDatadog: &MCPServerDatadogConfigurationProperty{
//   			Description: jsii.String("description"),
//   			EnabledElevatedTools: &[]*string{
//   				jsii.String("enabledElevatedTools"),
//   			},
//   			EnableWebhookUpdates: jsii.Boolean(false),
//   			Endpoint: jsii.String("endpoint"),
//   			Name: jsii.String("name"),
//   		},
//   		McpServerGrafana: &MCPServerGrafanaConfigurationProperty{
//   			EnabledElevatedTools: &[]*string{
//   				jsii.String("enabledElevatedTools"),
//   			},
//   			EnableWebhookUpdates: jsii.Boolean(false),
//   			Endpoint: jsii.String("endpoint"),
//   			Tools: &[]*string{
//   				jsii.String("tools"),
//   			},
//   		},
//   		McpServerNewRelic: &MCPServerNewRelicConfigurationProperty{
//   			AccountId: jsii.String("accountId"),
//   			Endpoint: jsii.String("endpoint"),
//   		},
//   		McpServerSigV4: &MCPServerSigV4ConfigurationProperty{
//   			Tools: &[]*string{
//   				jsii.String("tools"),
//   			},
//   		},
//   		McpServerSplunk: &MCPServerSplunkConfigurationProperty{
//   			Description: jsii.String("description"),
//   			EnableWebhookUpdates: jsii.Boolean(false),
//   			Endpoint: jsii.String("endpoint"),
//   			Name: jsii.String("name"),
//   		},
//   		PagerDuty: &PagerDutyConfigurationProperty{
//   			CustomerEmail: jsii.String("customerEmail"),
//   			EnableWebhookUpdates: jsii.Boolean(false),
//   			Services: &[]*string{
//   				jsii.String("services"),
//   			},
//   		},
//   		ReleaseManagement: &ReleaseManagementConfigurationProperty{
//   			Name: jsii.String("name"),
//   			NetworkAccess: &NetworkAccessConfigurationProperty{
//   				PrivateAccess: &PrivateNetworkAccessProperty{
//   					PrivateConnectionName: jsii.String("privateConnectionName"),
//   					RuntimeRoleArn: jsii.String("runtimeRoleArn"),
//   				},
//   			},
//   		},
//   		ServiceNow: &ServiceNowConfigurationProperty{
//   			EnableWebhookUpdates: jsii.Boolean(false),
//   			InstanceId: jsii.String("instanceId"),
//   		},
//   		Slack: &SlackConfigurationProperty{
//   			Bidirectional: &SlackBidirectionalConfigurationProperty{
//   				Enabled: jsii.Boolean(false),
//   				RoleArn: jsii.String("roleArn"),
//   			},
//   			TransmissionTarget: &SlackTransmissionTargetProperty{
//   				IncidentResponseTarget: &SlackChannelProperty{
//   					ChannelId: jsii.String("channelId"),
//   					ChannelName: jsii.String("channelName"),
//   				},
//   			},
//   			WorkspaceId: jsii.String("workspaceId"),
//   			WorkspaceName: jsii.String("workspaceName"),
//   		},
//   		SourceAws: &SourceAwsConfigurationProperty{
//   			AccountId: jsii.String("accountId"),
//   			AccountType: jsii.String("accountType"),
//   			AgentElevatedRoleArn: jsii.String("agentElevatedRoleArn"),
//   			AssumableRoleArn: jsii.String("assumableRoleArn"),
//   			Resources: &[]interface{}{
//   				&AWSResourceProperty{
//   					ResourceArn: jsii.String("resourceArn"),
//   					ResourceMetadata: resourceMetadata,
//   					ResourceType: jsii.String("resourceType"),
//   				},
//   			},
//   			Tags: &[]KeyValuePairProperty{
//   				&KeyValuePairProperty{
//   					Key: jsii.String("key"),
//   					Value: jsii.String("value"),
//   				},
//   			},
//   		},
//   	},
//   	LinkedAssociationIds: &[]*string{
//   		jsii.String("linkedAssociationIds"),
//   	},
//   	ServiceId: jsii.String("serviceId"),
//   }, &CfnPropertyMixinOptions{
//   	Strategy: mergeStrategy,
//   })
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-devopsagent-association.html
//
type CfnAssociationPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnAssociationMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnAssociationPropsMixin
type jsiiProxy_CfnAssociationPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnAssociationPropsMixin) Props() *CfnAssociationMixinProps {
	var returns *CfnAssociationMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAssociationPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::DevOpsAgent::Association`.
func NewCfnAssociationPropsMixin(props *CfnAssociationMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnAssociationPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnAssociationPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnAssociationPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_devopsagent.CfnAssociationPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::DevOpsAgent::Association`.
func NewCfnAssociationPropsMixin_Override(c CfnAssociationPropsMixin, props *CfnAssociationMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_devopsagent.CfnAssociationPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnAssociationPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnAssociationPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_devopsagent.CfnAssociationPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnAssociationPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_devopsagent.CfnAssociationPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnAssociationPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnAssociationPropsMixin) Supports(construct constructs.IConstruct) *bool {
	if err := c.validateSupportsParameters(construct); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.Invoke(
		c,
		"supports",
		[]interface{}{construct},
		&returns,
	)

	return returns
}

