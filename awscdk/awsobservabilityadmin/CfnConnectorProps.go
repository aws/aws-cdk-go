package awsobservabilityadmin

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for defining a `CfnConnector`.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   var all interface{}
//
//   cfnConnectorProps := &CfnConnectorProps{
//   	ConnectorConfiguration: &ConnectorConfigurationProperty{
//   		Azure: &AzureConnectorConfigurationProperty{
//   			ClientIdentifier: jsii.String("clientIdentifier"),
//   			TenantIdentifier: jsii.String("tenantIdentifier"),
//   		},
//   	},
//   	Name: jsii.String("name"),
//   	RoleArn: jsii.String("roleArn"),
//
//   	// the properties below are optional
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   	TelemetryManifest: &TelemetryManifestProperty{
//   		Source: &TelemetryManifestSourceProperty{
//   			Azure: &[]interface{}{
//   				&AzureScopeItemProperty{
//   					Scope: &AzureScopeProperty{
//   						Regions: &[]*string{
//   							jsii.String("regions"),
//   						},
//   						Resources: &[]interface{}{
//   							&AzureResourceIdScopeProperty{
//   								Region: jsii.String("region"),
//   								ResourceIds: &[]*string{
//   									jsii.String("resourceIds"),
//   								},
//   							},
//   						},
//   						ResourceTypes: &[]*string{
//   							jsii.String("resourceTypes"),
//   						},
//   						Subscriptions: &AzureSubscriptionScopeProperty{
//   							All: all,
//   							Ids: &[]*string{
//   								jsii.String("ids"),
//   							},
//   						},
//   						TagFilters: &[]interface{}{
//   							&TagFilterProperty{
//   								Key: jsii.String("key"),
//   								Values: &[]*string{
//   									jsii.String("values"),
//   								},
//   							},
//   						},
//   					},
//   					TelemetryTypes: &[]*string{
//   						jsii.String("telemetryTypes"),
//   					},
//   				},
//   			},
//   		},
//
//   		// the properties below are optional
//   		Infrastructure: &TelemetryManifestInfrastructureProperty{
//   			Azure: &AzureInfrastructureProperty{
//   				EventHubs: &[]interface{}{
//   					&AzureEventHubConfigurationProperty{
//   						PartitionCount: jsii.Number(123),
//   						Tier: jsii.String("tier"),
//   					},
//   				},
//   				FlowLogs: &AzureFlowLogsInfrastructureProperty{
//   					AwsManaged: &AwsManagedProperty{
//   						RetentionDays: jsii.Number(123),
//   					},
//   					CustomerManaged: &CustomerManagedProperty{
//   						StorageAccounts: &[]interface{}{
//   							&AzureFlowLogStorageAccountScopeProperty{
//   								Region: jsii.String("region"),
//   								StorageAccountIds: &[]*string{
//   									jsii.String("storageAccountIds"),
//   								},
//   							},
//   						},
//   					},
//   				},
//   				SubscriptionId: jsii.String("subscriptionId"),
//   			},
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-observabilityadmin-connector.html
//
type CfnConnectorProps struct {
	// The provider-specific configuration of the connector.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-observabilityadmin-connector.html#cfn-observabilityadmin-connector-connectorconfiguration
	//
	ConnectorConfiguration interface{} `field:"required" json:"connectorConfiguration" yaml:"connectorConfiguration"`
	// The name of the connector.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-observabilityadmin-connector.html#cfn-observabilityadmin-connector-name
	//
	Name *string `field:"required" json:"name" yaml:"name"`
	// The ARN of the IAM role the connector uses.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-observabilityadmin-connector.html#cfn-observabilityadmin-connector-rolearn
	//
	RoleArn *string `field:"required" json:"roleArn" yaml:"roleArn"`
	// An array of key-value pairs to apply to this resource.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-observabilityadmin-connector.html#cfn-observabilityadmin-connector-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
	// Which Azure telemetry the connector collects, and the Azure infrastructure that carries it.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-observabilityadmin-connector.html#cfn-observabilityadmin-connector-telemetrymanifest
	//
	TelemetryManifest interface{} `field:"optional" json:"telemetryManifest" yaml:"telemetryManifest"`
}

