package awsobservabilityadmin


// The telemetry sources.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   var all interface{}
//
//   telemetryManifestSourceProperty := &TelemetryManifestSourceProperty{
//   	Azure: &[]interface{}{
//   		&AzureScopeItemProperty{
//   			Scope: &AzureScopeProperty{
//   				Regions: &[]*string{
//   					jsii.String("regions"),
//   				},
//   				Resources: &[]interface{}{
//   					&AzureResourceIdScopeProperty{
//   						Region: jsii.String("region"),
//   						ResourceIds: &[]*string{
//   							jsii.String("resourceIds"),
//   						},
//   					},
//   				},
//   				ResourceTypes: &[]*string{
//   					jsii.String("resourceTypes"),
//   				},
//   				Subscriptions: &AzureSubscriptionScopeProperty{
//   					All: all,
//   					Ids: &[]*string{
//   						jsii.String("ids"),
//   					},
//   				},
//   				TagFilters: &[]interface{}{
//   					&TagFilterProperty{
//   						Key: jsii.String("key"),
//   						Values: &[]*string{
//   							jsii.String("values"),
//   						},
//   					},
//   				},
//   			},
//   			TelemetryTypes: &[]*string{
//   				jsii.String("telemetryTypes"),
//   			},
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-observabilityadmin-connector-telemetrymanifestsource.html
//
type CfnConnectorPropsMixin_TelemetryManifestSourceProperty struct {
	// The Azure telemetry types to collect and the scope to collect them from.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-observabilityadmin-connector-telemetrymanifestsource.html#cfn-observabilityadmin-connector-telemetrymanifestsource-azure
	//
	Azure interface{} `field:"optional" json:"azure" yaml:"azure"`
}

