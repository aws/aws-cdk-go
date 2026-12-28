package awsrobomaker


// Properties for CfnRobotApplicationPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_robomaker as robomaker } from '@aws-cdk/cfn-property-mixins';
//   const cfnRobotApplicationMixinProps: robomaker.CfnRobotApplicationMixinProps = {
//     currentRevisionId: 'currentRevisionId',
//     environment: 'environment',
//     name: 'name',
//     robotSoftwareSuite: {
//       name: 'name',
//       version: 'version',
//     },
//     sources: [{
//       architecture: 'architecture',
//       s3Bucket: 's3Bucket',
//       s3Key: 's3Key',
//     }],
//     tags: {
//       tagsKey: 'tags',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-robomaker-robotapplication.html
//
type CfnRobotApplicationMixinProps struct {
	// The current revision id.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-robomaker-robotapplication.html#cfn-robomaker-robotapplication-currentrevisionid
	//
	CurrentRevisionId *string `field:"optional" json:"currentRevisionId" yaml:"currentRevisionId"`
	// The environment of the robot application.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-robomaker-robotapplication.html#cfn-robomaker-robotapplication-environment
	//
	Environment *string `field:"optional" json:"environment" yaml:"environment"`
	// The name of the robot application.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-robomaker-robotapplication.html#cfn-robomaker-robotapplication-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
	// The robot software suite used by the robot application.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-robomaker-robotapplication.html#cfn-robomaker-robotapplication-robotsoftwaresuite
	//
	RobotSoftwareSuite interface{} `field:"optional" json:"robotSoftwareSuite" yaml:"robotSoftwareSuite"`
	// The sources of the robot application.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-robomaker-robotapplication.html#cfn-robomaker-robotapplication-sources
	//
	Sources interface{} `field:"optional" json:"sources" yaml:"sources"`
	// A map that contains tag keys and tag values that are attached to the robot application.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-robomaker-robotapplication.html#cfn-robomaker-robotapplication-tags
	//
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
}

