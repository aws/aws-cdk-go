package awsredshiftserverless


// The endpoint used to connect to Amazon Redshift Serverless with express configuration.
//
// The port is always 5439. Not returned in AWS Regions where the endpoint is not yet available.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_redshiftserverless as redshiftserverless } from '@aws-cdk/cfn-property-mixins';
//   const endpointProperty: redshiftserverless.CfnExpressConfigurationPropsMixin.EndpointProperty = {
//     address: 'address',
//     port: 123,
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-redshiftserverless-expressconfiguration-endpoint.html
//
type CfnExpressConfigurationPropsMixin_EndpointProperty struct {
	// The DNS address of the endpoint.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-redshiftserverless-expressconfiguration-endpoint.html#cfn-redshiftserverless-expressconfiguration-endpoint-address
	//
	Address *string `field:"optional" json:"address" yaml:"address"`
	// The port that Amazon Redshift Serverless listens on.
	//
	// The value is always 5439.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-redshiftserverless-expressconfiguration-endpoint.html#cfn-redshiftserverless-expressconfiguration-endpoint-port
	//
	Port *float64 `field:"optional" json:"port" yaml:"port"`
}

