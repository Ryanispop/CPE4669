#THIS CODE DOESN"T NEED TO CHANGE
import sys
import json
import keras
import tensorflow as tf
from keras.datasets import mnist
#from keras.utils import np_utils
from keras.models import Sequential
from keras.utils import to_categorical
from keras.layers import Dense
from keras.layers import Dropout
from keras.layers import Flatten
from keras.layers import Conv2D
from keras.layers import MaxPooling2D
#from tensorflow.keras import optimizers
from keras import backend as K
import argparse
import shortuuid

# construct the argument parser and parse the arguments
ap = argparse.ArgumentParser()
ap.add_argument("-t", "--tuner", required=True, type=str,
	choices=["hyperband", "random", "bayesian"],
	help="type of hyperparameter tuner we'll be using")
#ap.add_argument("-p", "--plot", required=True,
#	help="path to output accuracy/loss plot")
ap.add_argument("-lr", "--learningrate", required=False,
  help="value for learningrate")
ap.add_argument("-mo", "--momentum", required=False,
  help="value for momentum")
ap.add_argument("-ep", "--epochs", required=False,
  help="value for epochs")
args = vars(ap.parse_args())



#default lr is 0.01
if float(args["learningrate"]) <= 0:
  learningrate=0.01
else:
  learningrate=float(args["learningrate"])
#default momentum is 0.1
if float(args["momentum"]) <= 0:
  momentum=0.1
else:
  momentum=float(args["momentum"])
#defaul epochs is 2
if float(args["epochs"]) <= 0:
  epochs=2
else:
  epochs=int(args["epochs"])

#  to split the data of training and testing sets
(x_train, y_train), (x_test, y_test) = mnist.load_data()

#Data Preprocessing
x_train = x_train.reshape(x_train.shape[0], 28, 28, 1)
x_test = x_test.reshape(x_test.shape[0], 28, 28, 1)
input_shape = (28, 28, 1)
# conversion of class vectors to matrices of  binary class
batch_size = 128
num_classes = 10


y_train = keras.utils.to_categorical(y_train, num_classes)
y_test = keras.utils.to_categorical(y_test, num_classes)
x_train = x_train.astype('float32')
x_test = x_test.astype('float32')
x_train /= 255
x_test /= 255

#create model
model = Sequential()
model.add(Conv2D(32, kernel_size=(3, 3),activation='relu',input_shape=input_shape))
model.add(Conv2D(64, (3, 3), activation='relu'))
model.add(MaxPooling2D(pool_size=(2, 2)))
model.add(Dropout(0.25))
model.add(Flatten())
model.add(Dense(num_classes, activation='softmax'))

optimizer = keras.optimizers.SGD(
    learning_rate=learningrate,
    momentum=momentum,
)

model.compile(
    loss=keras.losses.categorical_crossentropy,
    optimizer=optimizer,
    metrics=["accuracy"],
)
#train
hist = model.fit(x_train, y_train,batch_size=batch_size,epochs=epochs,verbose=0,validation_data=(x_test, y_test))
#print("The model has successfully trained")
filename='./modelSaved/'+shortuuid.uuid()+'.h5'
model.save(filename)
#print("Saving the bot as mnist.h5")

#evaluate
score = model.evaluate(x_test, y_test, verbose=0)
#print('Test loss: ', score[0])
print('Test Accuracy: ', score[1])

#print model parameters and Test Accuracy to a txt file
with open("output.txt", "a") as outfile:
    outfile.write(str(score[1]))
    outfile.write('\n')
