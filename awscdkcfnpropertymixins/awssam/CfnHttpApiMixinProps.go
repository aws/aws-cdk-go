package awssam


// Properties for CfnHttpApiPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sam as sam } from '@aws-cdk/cfn-property-mixins';
//
//   declare const authorizers: any;
//   declare const definitionBody: any;
//   const cfnHttpApiMixinProps: sam.CfnHttpApiMixinProps = {
//     accessLogSetting: {
//       destinationArn: 'destinationArn',
//       format: 'format',
//     },
//     auth: {
//       authorizers: authorizers,
//       defaultAuthorizer: 'defaultAuthorizer',
//     },
//     corsConfiguration: false,
//     defaultRouteSettings: {
//       dataTraceEnabled: false,
//       detailedMetricsEnabled: false,
//       loggingLevel: 'loggingLevel',
//       throttlingBurstLimit: 123,
//       throttlingRateLimit: 123,
//     },
//     definitionBody: definitionBody,
//     definitionUri: 'definitionUri',
//     description: 'description',
//     disableExecuteApiEndpoint: false,
//     domain: {
//       basePath: 'basePath',
//       certificateArn: 'certificateArn',
//       domainName: 'domainName',
//       endpointConfiguration: 'endpointConfiguration',
//       mutualTlsAuthentication: {
//         truststoreUri: 'truststoreUri',
//         truststoreVersion: false,
//       },
//       route53: {
//         distributedDomainName: 'distributedDomainName',
//         evaluateTargetHealth: false,
//         hostedZoneId: 'hostedZoneId',
//         hostedZoneName: 'hostedZoneName',
//         ipV6: false,
//       },
//       securityPolicy: 'securityPolicy',
//     },
//     failOnWarnings: false,
//     routeSettings: {
//       dataTraceEnabled: false,
//       detailedMetricsEnabled: false,
//       loggingLevel: 'loggingLevel',
//       throttlingBurstLimit: 123,
//       throttlingRateLimit: 123,
//     },
//     stageName: 'stageName',
//     stageVariables: {
//       stageVariablesKey: 'stageVariables',
//     },
//     tags: {
//       tagsKey: 'tags',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-serverless-httpapi.html
//
type CfnHttpApiMixinProps struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-serverless-httpapi.html#cfn-serverless-httpapi-accesslogsetting
	//
	AccessLogSetting interface{} `field:"optional" json:"accessLogSetting" yaml:"accessLogSetting"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-serverless-httpapi.html#cfn-serverless-httpapi-auth
	//
	Auth interface{} `field:"optional" json:"auth" yaml:"auth"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-serverless-httpapi.html#cfn-serverless-httpapi-corsconfiguration
	//
	CorsConfiguration interface{} `field:"optional" json:"corsConfiguration" yaml:"corsConfiguration"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-serverless-httpapi.html#cfn-serverless-httpapi-defaultroutesettings
	//
	DefaultRouteSettings interface{} `field:"optional" json:"defaultRouteSettings" yaml:"defaultRouteSettings"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-serverless-httpapi.html#cfn-serverless-httpapi-definitionbody
	//
	DefinitionBody interface{} `field:"optional" json:"definitionBody" yaml:"definitionBody"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-serverless-httpapi.html#cfn-serverless-httpapi-definitionuri
	//
	DefinitionUri interface{} `field:"optional" json:"definitionUri" yaml:"definitionUri"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-serverless-httpapi.html#cfn-serverless-httpapi-description
	//
	Description *string `field:"optional" json:"description" yaml:"description"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-serverless-httpapi.html#cfn-serverless-httpapi-disableexecuteapiendpoint
	//
	DisableExecuteApiEndpoint interface{} `field:"optional" json:"disableExecuteApiEndpoint" yaml:"disableExecuteApiEndpoint"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-serverless-httpapi.html#cfn-serverless-httpapi-domain
	//
	Domain interface{} `field:"optional" json:"domain" yaml:"domain"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-serverless-httpapi.html#cfn-serverless-httpapi-failonwarnings
	//
	FailOnWarnings interface{} `field:"optional" json:"failOnWarnings" yaml:"failOnWarnings"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-serverless-httpapi.html#cfn-serverless-httpapi-routesettings
	//
	RouteSettings interface{} `field:"optional" json:"routeSettings" yaml:"routeSettings"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-serverless-httpapi.html#cfn-serverless-httpapi-stagename
	//
	StageName *string `field:"optional" json:"stageName" yaml:"stageName"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-serverless-httpapi.html#cfn-serverless-httpapi-stagevariables
	//
	StageVariables interface{} `field:"optional" json:"stageVariables" yaml:"stageVariables"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-serverless-httpapi.html#cfn-serverless-httpapi-tags
	//
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
}

