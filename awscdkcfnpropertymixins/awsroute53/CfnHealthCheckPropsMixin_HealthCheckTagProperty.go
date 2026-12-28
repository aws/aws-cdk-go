package awsroute53


// The `HealthCheckTag` property describes one key-value pair that is associated with an `AWS::Route53::HealthCheck` resource.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_route53 as route53 } from '@aws-cdk/cfn-property-mixins';
//   const healthCheckTagProperty: route53.CfnHealthCheckPropsMixin.HealthCheckTagProperty = {
//     key: 'key',
//     value: 'value',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-route53-healthcheck-healthchecktag.html
//
type CfnHealthCheckPropsMixin_HealthCheckTagProperty struct {
	// The value of `Key` depends on the operation that you want to perform:.
	//
	// - *Add a tag to a health check or hosted zone* : `Key` is the name that you want to give the new tag.
	// - *Edit a tag* : `Key` is the name of the tag that you want to change the `Value` for.
	// - *Delete a key* : `Key` is the name of the tag you want to remove.
	// - *Give a name to a health check* : Edit the default `Name` tag. In the Amazon Route 53 console, the list of your health checks includes a *Name* column that lets you see the name that you've given to each health check.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-route53-healthcheck-healthchecktag.html#cfn-route53-healthcheck-healthchecktag-key
	//
	Key *string `field:"optional" json:"key" yaml:"key"`
	// The value of `Value` depends on the operation that you want to perform:.
	//
	// - *Add a tag to a health check or hosted zone* : `Value` is the value that you want to give the new tag.
	// - *Edit a tag* : `Value` is the new value that you want to assign the tag.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-route53-healthcheck-healthchecktag.html#cfn-route53-healthcheck-healthchecktag-value
	//
	Value *string `field:"optional" json:"value" yaml:"value"`
}

