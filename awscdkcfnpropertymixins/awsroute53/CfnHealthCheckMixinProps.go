package awsroute53


// Properties for CfnHealthCheckPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_route53 as route53 } from '@aws-cdk/cfn-property-mixins';
//   const cfnHealthCheckMixinProps: route53.CfnHealthCheckMixinProps = {
//     healthCheckConfig: {
//       alarmIdentifier: {
//         name: 'name',
//         region: 'region',
//       },
//       childHealthChecks: ['childHealthChecks'],
//       enableSni: false,
//       endpointType: 'endpointType',
//       failureThreshold: 123,
//       fullyQualifiedDomainName: 'fullyQualifiedDomainName',
//       healthCheckSourceId: 'healthCheckSourceId',
//       healthThreshold: 123,
//       insufficientDataHealthStatus: 'insufficientDataHealthStatus',
//       inverted: false,
//       ipAddress: 'ipAddress',
//       measureLatency: false,
//       port: 123,
//       regions: ['regions'],
//       requestInterval: 123,
//       resourcePath: 'resourcePath',
//       routingControlArn: 'routingControlArn',
//       searchString: 'searchString',
//       type: 'type',
//     },
//     healthCheckTags: [{
//       key: 'key',
//       value: 'value',
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-route53-healthcheck.html
//
type CfnHealthCheckMixinProps struct {
	// A complex type that contains detailed information about one health check.
	//
	// For the values to enter for `HealthCheckConfig` , see [HealthCheckConfig](https://docs.aws.amazon.com/Route53/latest/APIReference/API_HealthCheckConfig.html)
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-route53-healthcheck.html#cfn-route53-healthcheck-healthcheckconfig
	//
	HealthCheckConfig interface{} `field:"optional" json:"healthCheckConfig" yaml:"healthCheckConfig"`
	// The `HealthCheckTags` property describes key-value pairs that are associated with an `AWS::Route53::HealthCheck` resource.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-route53-healthcheck.html#cfn-route53-healthcheck-healthchecktags
	//
	HealthCheckTags *[]*CfnHealthCheckPropsMixin_HealthCheckTagProperty `field:"optional" json:"healthCheckTags" yaml:"healthCheckTags"`
}

