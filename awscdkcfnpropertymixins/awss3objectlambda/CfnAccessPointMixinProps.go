package awss3objectlambda


// Properties for CfnAccessPointPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_s3objectlambda as s3objectlambda } from '@aws-cdk/cfn-property-mixins';
//
//   declare const contentTransformation: any;
//   const cfnAccessPointMixinProps: s3objectlambda.CfnAccessPointMixinProps = {
//     name: 'name',
//     objectLambdaConfiguration: {
//       allowedFeatures: ['allowedFeatures'],
//       cloudWatchMetricsEnabled: false,
//       supportingAccessPoint: 'supportingAccessPoint',
//       transformationConfigurations: [{
//         actions: ['actions'],
//         contentTransformation: contentTransformation,
//       }],
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-s3objectlambda-accesspoint.html
//
type CfnAccessPointMixinProps struct {
	// The name of this access point.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-s3objectlambda-accesspoint.html#cfn-s3objectlambda-accesspoint-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
	// A configuration used when creating an Object Lambda Access Point.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-s3objectlambda-accesspoint.html#cfn-s3objectlambda-accesspoint-objectlambdaconfiguration
	//
	ObjectLambdaConfiguration interface{} `field:"optional" json:"objectLambdaConfiguration" yaml:"objectLambdaConfiguration"`
}

