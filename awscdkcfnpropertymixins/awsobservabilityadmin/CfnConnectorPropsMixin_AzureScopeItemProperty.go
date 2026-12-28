package awsobservabilityadmin


// A set of Azure telemetry types and the scope to collect them from.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   var all interface{}
//
//   azureScopeItemProperty := &AzureScopeItemProperty{
//   	Scope: &AzureScopeProperty{
//   		Regions: &[]*string{
//   			jsii.String("regions"),
//   		},
//   		Resources: &[]interface{}{
//   			&AzureResourceIdScopeProperty{
//   				Region: jsii.String("region"),
//   				ResourceIds: &[]*string{
//   					jsii.String("resourceIds"),
//   				},
//   			},
//   		},
//   		ResourceTypes: &[]*string{
//   			jsii.String("resourceTypes"),
//   		},
//   		Subscriptions: &AzureSubscriptionScopeProperty{
//   			All: all,
//   			Ids: &[]*string{
//   				jsii.String("ids"),
//   			},
//   		},
//   		TagFilters: &[]interface{}{
//   			&TagFilterProperty{
//   				Key: jsii.String("key"),
//   				Values: &[]*string{
//   					jsii.String("values"),
//   				},
//   			},
//   		},
//   	},
//   	TelemetryTypes: &[]*string{
//   		jsii.String("telemetryTypes"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-observabilityadmin-connector-azurescopeitem.html
//
type CfnConnectorPropsMixin_AzureScopeItemProperty struct {
	// The Azure resources to collect telemetry from.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-observabilityadmin-connector-azurescopeitem.html#cfn-observabilityadmin-connector-azurescopeitem-scope
	//
	Scope interface{} `field:"optional" json:"scope" yaml:"scope"`
	// The Azure telemetry types.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-observabilityadmin-connector-azurescopeitem.html#cfn-observabilityadmin-connector-azurescopeitem-telemetrytypes
	//
	TelemetryTypes *[]*string `field:"optional" json:"telemetryTypes" yaml:"telemetryTypes"`
}

