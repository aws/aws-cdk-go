package awsresiliencehubv2


// Configuration for a report output destination.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_resiliencehubv2 as resiliencehubv2 } from '@aws-cdk/cfn-property-mixins';
//   const reportOutputConfigurationProperty: resiliencehubv2.CfnServicePropsMixin.ReportOutputConfigurationProperty = {
//     s3: {
//       bucketOwner: 'bucketOwner',
//       bucketPath: 'bucketPath',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-resiliencehubv2-service-reportoutputconfiguration.html
//
type CfnServicePropsMixin_ReportOutputConfigurationProperty struct {
	// S3 configuration for report output.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-resiliencehubv2-service-reportoutputconfiguration.html#cfn-resiliencehubv2-service-reportoutputconfiguration-s3
	//
	S3 interface{} `field:"optional" json:"s3" yaml:"s3"`
}

