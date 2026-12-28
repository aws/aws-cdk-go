package awsobservabilityadmin


// Which Azure telemetry the connector collects, and the Azure infrastructure that carries it.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   var all interface{}
//
//   telemetryManifestProperty := &TelemetryManifestProperty{
//   	Infrastructure: &TelemetryManifestInfrastructureProperty{
//   		Azure: &AzureInfrastructureProperty{
//   			EventHubs: &[]interface{}{
//   				&AzureEventHubConfigurationProperty{
//   					PartitionCount: jsii.Number(123),
//   					Tier: jsii.String("tier"),
//   				},
//   			},
//   			FlowLogs: &AzureFlowLogsInfrastructureProperty{
//   				AwsManaged: &AwsManagedProperty{
//   					RetentionDays: jsii.Number(123),
//   				},
//   				CustomerManaged: &CustomerManagedProperty{
//   					StorageAccounts: &[]interface{}{
//   						&AzureFlowLogStorageAccountScopeProperty{
//   							Region: jsii.String("region"),
//   							StorageAccountIds: &[]*string{
//   								jsii.String("storageAccountIds"),
//   							},
//   						},
//   					},
//   				},
//   			},
//   			SubscriptionId: jsii.String("subscriptionId"),
//   		},
//   	},
//   	Source: &TelemetryManifestSourceProperty{
//   		Azure: &[]interface{}{
//   			&AzureScopeItemProperty{
//   				Scope: &AzureScopeProperty{
//   					Regions: &[]*string{
//   						jsii.String("regions"),
//   					},
//   					Resources: &[]interface{}{
//   						&AzureResourceIdScopeProperty{
//   							Region: jsii.String("region"),
//   							ResourceIds: &[]*string{
//   								jsii.String("resourceIds"),
//   							},
//   						},
//   					},
//   					ResourceTypes: &[]*string{
//   						jsii.String("resourceTypes"),
//   					},
//   					Subscriptions: &AzureSubscriptionScopeProperty{
//   						All: all,
//   						Ids: &[]*string{
//   							jsii.String("ids"),
//   						},
//   					},
//   					TagFilters: &[]interface{}{
//   						&TagFilterProperty{
//   							Key: jsii.String("key"),
//   							Values: &[]*string{
//   								jsii.String("values"),
//   							},
//   						},
//   					},
//   				},
//   				TelemetryTypes: &[]*string{
//   					jsii.String("telemetryTypes"),
//   				},
//   			},
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-observabilityadmin-connector-telemetrymanifest.html
//
type CfnConnectorPropsMixin_TelemetryManifestProperty struct {
	// The Azure infrastructure for the telemetry.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-observabilityadmin-connector-telemetrymanifest.html#cfn-observabilityadmin-connector-telemetrymanifest-infrastructure
	//
	Infrastructure interface{} `field:"optional" json:"infrastructure" yaml:"infrastructure"`
	// The telemetry sources.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-observabilityadmin-connector-telemetrymanifest.html#cfn-observabilityadmin-connector-telemetrymanifest-source
	//
	Source interface{} `field:"optional" json:"source" yaml:"source"`
}

