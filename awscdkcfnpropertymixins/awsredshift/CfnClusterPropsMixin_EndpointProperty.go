package awsredshift


// Describes a connection endpoint.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_redshift as redshift } from '@aws-cdk/cfn-property-mixins';
//   const endpointProperty: redshift.CfnClusterPropsMixin.EndpointProperty = {
//     address: 'address',
//     port: 'port',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-redshift-cluster-endpoint.html
//
type CfnClusterPropsMixin_EndpointProperty struct {
	// The DNS address of the cluster.
	//
	// This property is read only.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-redshift-cluster-endpoint.html#cfn-redshift-cluster-endpoint-address
	//
	Address *string `field:"optional" json:"address" yaml:"address"`
	// The port that the database engine is listening on.
	//
	// This property is read only.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-redshift-cluster-endpoint.html#cfn-redshift-cluster-endpoint-port
	//
	Port *string `field:"optional" json:"port" yaml:"port"`
}

