package awsobservabilityadmin


// All subscriptions, or a list of subscription IDs.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   var all interface{}
//
//   azureSubscriptionScopeProperty := &AzureSubscriptionScopeProperty{
//   	All: all,
//   	Ids: &[]*string{
//   		jsii.String("ids"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-observabilityadmin-connector-azuresubscriptionscope.html
//
type CfnConnectorPropsMixin_AzureSubscriptionScopeProperty struct {
	// Every subscription the connector can access.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-observabilityadmin-connector-azuresubscriptionscope.html#cfn-observabilityadmin-connector-azuresubscriptionscope-all
	//
	All interface{} `field:"optional" json:"all" yaml:"all"`
	// The subscription IDs.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-observabilityadmin-connector-azuresubscriptionscope.html#cfn-observabilityadmin-connector-azuresubscriptionscope-ids
	//
	Ids *[]*string `field:"optional" json:"ids" yaml:"ids"`
}

