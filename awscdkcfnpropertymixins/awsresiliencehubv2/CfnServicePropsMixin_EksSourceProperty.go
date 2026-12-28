package awsresiliencehubv2


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_resiliencehubv2 as resiliencehubv2 } from '@aws-cdk/cfn-property-mixins';
//   const eksSourceProperty: resiliencehubv2.CfnServicePropsMixin.EksSourceProperty = {
//     clusterArn: 'clusterArn',
//     labelSelector: {
//       matchExpressions: [{
//         key: 'key',
//         operator: 'operator',
//         values: ['values'],
//       }],
//       matchLabels: {
//         matchLabelsKey: 'matchLabels',
//       },
//     },
//     namespaces: ['namespaces'],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-resiliencehubv2-service-ekssource.html
//
type CfnServicePropsMixin_EksSourceProperty struct {
	// ARN of the EKS cluster.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-resiliencehubv2-service-ekssource.html#cfn-resiliencehubv2-service-ekssource-clusterarn
	//
	ClusterArn *string `field:"optional" json:"clusterArn" yaml:"clusterArn"`
	// Kubernetes label selector that scopes discovery to matching objects in the specified namespaces.
	//
	// An object must satisfy both MatchLabels and MatchExpressions. Specify at least one of them; a selector carrying neither is treated as though no selector were supplied, and all supported objects in the specified namespaces are discovered.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-resiliencehubv2-service-ekssource.html#cfn-resiliencehubv2-service-ekssource-labelselector
	//
	LabelSelector interface{} `field:"optional" json:"labelSelector" yaml:"labelSelector"`
	// EKS namespaces.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-resiliencehubv2-service-ekssource.html#cfn-resiliencehubv2-service-ekssource-namespaces
	//
	Namespaces *[]*string `field:"optional" json:"namespaces" yaml:"namespaces"`
}

