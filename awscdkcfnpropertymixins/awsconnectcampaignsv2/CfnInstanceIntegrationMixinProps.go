package awsconnectcampaignsv2


// Properties for CfnInstanceIntegrationPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   cfnInstanceIntegrationMixinProps := &CfnInstanceIntegrationMixinProps{
//   	ConnectInstanceId: jsii.String("connectInstanceId"),
//   	IntegrationArn: jsii.String("integrationArn"),
//   	IntegrationType: jsii.String("integrationType"),
//   	ObjectTypeNames: map[string]*string{
//   		"objectTypeNamesKey": jsii.String("objectTypeNames"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-connectcampaignsv2-instanceintegration.html
//
type CfnInstanceIntegrationMixinProps struct {
	// Amazon Connect Instance Id.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-connectcampaignsv2-instanceintegration.html#cfn-connectcampaignsv2-instanceintegration-connectinstanceid
	//
	ConnectInstanceId *string `field:"optional" json:"connectInstanceId" yaml:"connectInstanceId"`
	// ARN of the integrated resource: a Customer Profiles DomainArn, a Q in Connect KnowledgeBaseArn, or a Lambda FunctionArn, depending on IntegrationType.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-connectcampaignsv2-instanceintegration.html#cfn-connectcampaignsv2-instanceintegration-integrationarn
	//
	IntegrationArn *string `field:"optional" json:"integrationArn" yaml:"integrationArn"`
	// The type of the integrated resource.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-connectcampaignsv2-instanceintegration.html#cfn-connectcampaignsv2-instanceintegration-integrationtype
	//
	IntegrationType *string `field:"optional" json:"integrationType" yaml:"integrationType"`
	// Map of Customer Profiles ObjectTypeName per event type.
	//
	// Only valid for CUSTOMER_PROFILES integrations, and the only field that can be updated in place.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-connectcampaignsv2-instanceintegration.html#cfn-connectcampaignsv2-instanceintegration-objecttypenames
	//
	ObjectTypeNames interface{} `field:"optional" json:"objectTypeNames" yaml:"objectTypeNames"`
}

