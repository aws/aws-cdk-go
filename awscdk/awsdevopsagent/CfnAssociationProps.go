package awsdevopsagent


// Properties for defining a `CfnAssociation`.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   var resourceMetadata interface{}
//
//   cfnAssociationProps := &CfnAssociationProps{
//   	AgentSpaceId: jsii.String("agentSpaceId"),
//   	Configuration: &ServiceConfigurationProperty{
//   		Aws: &AWSConfigurationProperty{
//   			AccountId: jsii.String("accountId"),
//   			AccountType: jsii.String("accountType"),
//   			AssumableRoleArn: jsii.String("assumableRoleArn"),
//
//   			// the properties below are optional
//   			AgentElevatedRoleArn: jsii.String("agentElevatedRoleArn"),
//   			Resources: &[]interface{}{
//   				&AWSResourceProperty{
//   					ResourceArn: jsii.String("resourceArn"),
//
//   					// the properties below are optional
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
//   			EnvId: jsii.String("envId"),
//
//   			// the properties below are optional
//   			EnableWebhookUpdates: jsii.Boolean(false),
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
//   			RepoId: jsii.String("repoId"),
//   			RepoName: jsii.String("repoName"),
//
//   			// the properties below are optional
//   			ReleaseManagementAssociationId: jsii.String("releaseManagementAssociationId"),
//   		},
//   		GitLab: &GitLabConfigurationProperty{
//   			ProjectId: jsii.String("projectId"),
//   			ProjectPath: jsii.String("projectPath"),
//
//   			// the properties below are optional
//   			EnableWebhookUpdates: jsii.Boolean(false),
//   			InstanceIdentifier: jsii.String("instanceIdentifier"),
//   			ReleaseManagementAssociationId: jsii.String("releaseManagementAssociationId"),
//   		},
//   		McpServer: &MCPServerConfigurationProperty{
//   			Tools: &[]*string{
//   				jsii.String("tools"),
//   			},
//
//   			// the properties below are optional
//   			Description: jsii.String("description"),
//   			EnableWebhookUpdates: jsii.Boolean(false),
//   			Endpoint: jsii.String("endpoint"),
//   			Name: jsii.String("name"),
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
//   			Endpoint: jsii.String("endpoint"),
//
//   			// the properties below are optional
//   			EnabledElevatedTools: &[]*string{
//   				jsii.String("enabledElevatedTools"),
//   			},
//   			EnableWebhookUpdates: jsii.Boolean(false),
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
//   			Services: &[]*string{
//   				jsii.String("services"),
//   			},
//
//   			// the properties below are optional
//   			EnableWebhookUpdates: jsii.Boolean(false),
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
//   			TransmissionTarget: &SlackTransmissionTargetProperty{
//   				IncidentResponseTarget: &SlackChannelProperty{
//   					ChannelId: jsii.String("channelId"),
//
//   					// the properties below are optional
//   					ChannelName: jsii.String("channelName"),
//   				},
//   			},
//   			WorkspaceId: jsii.String("workspaceId"),
//   			WorkspaceName: jsii.String("workspaceName"),
//
//   			// the properties below are optional
//   			Bidirectional: &SlackBidirectionalConfigurationProperty{
//   				RoleArn: jsii.String("roleArn"),
//
//   				// the properties below are optional
//   				Enabled: jsii.Boolean(false),
//   			},
//   		},
//   		SourceAws: &SourceAwsConfigurationProperty{
//   			AccountId: jsii.String("accountId"),
//   			AccountType: jsii.String("accountType"),
//   			AssumableRoleArn: jsii.String("assumableRoleArn"),
//
//   			// the properties below are optional
//   			AgentElevatedRoleArn: jsii.String("agentElevatedRoleArn"),
//   			Resources: &[]interface{}{
//   				&AWSResourceProperty{
//   					ResourceArn: jsii.String("resourceArn"),
//
//   					// the properties below are optional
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
//   	ServiceId: jsii.String("serviceId"),
//
//   	// the properties below are optional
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
//   	LinkedAssociationIds: &[]*string{
//   		jsii.String("linkedAssociationIds"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-devopsagent-association.html
//
type CfnAssociationProps struct {
	// The unique identifier of the Agent Space.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-devopsagent-association.html#cfn-devopsagent-association-agentspaceid
	//
	AgentSpaceId *string `field:"required" json:"agentSpaceId" yaml:"agentSpaceId"`
	// The configuration that directs how the Agent Space interacts with the given service.
	//
	// You can specify only one configuration type per association.
	//
	// *Allowed Values* : `SourceAws` | `Aws` | `GitHub` | `GitLab` | `Slack` | `Dynatrace` | `ServiceNow` | `MCPServer` | `MCPServerNewRelic` | `MCPServerDatadog` | `MCPServerSplunk` | `EventChannel`.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-devopsagent-association.html#cfn-devopsagent-association-configuration
	//
	Configuration interface{} `field:"required" json:"configuration" yaml:"configuration"`
	// The identifier for the associated service.
	//
	// For `SourceAws` and `Aws` configurations, this must be `aws` . For all other service types, this is a UUID generated from the RegisterService command.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-devopsagent-association.html#cfn-devopsagent-association-serviceid
	//
	ServiceId *string `field:"required" json:"serviceId" yaml:"serviceId"`
	// Automated AWS DevOps Agent capabilities for the repository in this association.
	//
	// Code change risk analysis analyzes pull requests and merge requests for deployment risk, and automated testing extends that analysis by running tests against the change. Capabilities are supported for GitHub and GitLab associations. When this property is set, it fully defines both capabilities below: a capability omitted here is removed from the association. Removing this property from a template that previously set it disables both capabilities. Capabilities configured outside CloudFormation are left unchanged only while this property has never been set. On rollback, both capabilities are restored to the previous template's values, not to settings made outside CloudFormation. Other capabilities on the association are not affected. Updates read and rewrite the association's full capability set, so a capability change made outside CloudFormation while a stack update is in progress may be overwritten.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-devopsagent-association.html#cfn-devopsagent-association-capabilities
	//
	Capabilities interface{} `field:"optional" json:"capabilities" yaml:"capabilities"`
	// Set of linked association IDs for parent-child relationships.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-devopsagent-association.html#cfn-devopsagent-association-linkedassociationids
	//
	LinkedAssociationIds *[]*string `field:"optional" json:"linkedAssociationIds" yaml:"linkedAssociationIds"`
}

