package awsecs


// The filters that determine which gateway ingress paths a connector applies to.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   gatewayConnectorFiltersProperty := &GatewayConnectorFiltersProperty{
//   	AccessTypes: &[]*string{
//   		jsii.String("accessTypes"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ecs-service-gatewayconnectorfilters.html
//
type CfnServicePropsMixin_GatewayConnectorFiltersProperty struct {
	// The access types of the gateway ingress paths that the connector applies to.
	//
	// The access type can be one of the following values:
	//   +  ``PUBLIC`` - The ingress path is publicly accessible.
	//   +  ``PRIVATE`` - The ingress path is only accessible privately.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ecs-service-gatewayconnectorfilters.html#cfn-ecs-service-gatewayconnectorfilters-accesstypes
	//
	AccessTypes *[]*string `field:"optional" json:"accessTypes" yaml:"accessTypes"`
}

