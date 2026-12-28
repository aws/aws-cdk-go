package awsobservabilityadmin


// The Azure resources to collect telemetry from.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   var all interface{}
//
//   azureScopeProperty := &AzureScopeProperty{
//   	Regions: &[]*string{
//   		jsii.String("regions"),
//   	},
//   	Resources: &[]interface{}{
//   		&AzureResourceIdScopeProperty{
//   			Region: jsii.String("region"),
//   			ResourceIds: &[]*string{
//   				jsii.String("resourceIds"),
//   			},
//   		},
//   	},
//   	ResourceTypes: &[]*string{
//   		jsii.String("resourceTypes"),
//   	},
//   	Subscriptions: &AzureSubscriptionScopeProperty{
//   		All: all,
//   		Ids: &[]*string{
//   			jsii.String("ids"),
//   		},
//   	},
//   	TagFilters: &[]interface{}{
//   		&TagFilterProperty{
//   			Key: jsii.String("key"),
//   			Values: &[]*string{
//   				jsii.String("values"),
//   			},
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-observabilityadmin-connector-azurescope.html
//
type CfnConnectorPropsMixin_AzureScopeProperty struct {
	// The Azure regions.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-observabilityadmin-connector-azurescope.html#cfn-observabilityadmin-connector-azurescope-regions
	//
	Regions *[]*string `field:"optional" json:"regions" yaml:"regions"`
	// Specific Azure resources, grouped by region.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-observabilityadmin-connector-azurescope.html#cfn-observabilityadmin-connector-azurescope-resources
	//
	Resources interface{} `field:"optional" json:"resources" yaml:"resources"`
	// The Azure resource types.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-observabilityadmin-connector-azurescope.html#cfn-observabilityadmin-connector-azurescope-resourcetypes
	//
	ResourceTypes *[]*string `field:"optional" json:"resourceTypes" yaml:"resourceTypes"`
	// All subscriptions, or a list of subscription IDs.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-observabilityadmin-connector-azurescope.html#cfn-observabilityadmin-connector-azurescope-subscriptions
	//
	Subscriptions interface{} `field:"optional" json:"subscriptions" yaml:"subscriptions"`
	// Azure resource tag filters.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-observabilityadmin-connector-azurescope.html#cfn-observabilityadmin-connector-azurescope-tagfilters
	//
	TagFilters interface{} `field:"optional" json:"tagFilters" yaml:"tagFilters"`
}

